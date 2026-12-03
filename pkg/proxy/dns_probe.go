package proxy

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	dnslist "agy-patcher/dns"
	"agy-patcher/internal/hostenv"
)

const (
	// DefaultRepoCatalogURL points to the repository DNS provider catalog that can be refreshed without rebuilding.
	DefaultRepoCatalogURL = "https://raw.githubusercontent.com/CogniDevs/agy-patcher/main/dns/providers.json"
	// DefaultDNSAIEndpointsURL points to the live DNS-AI node manifest used as a best-effort IP refresh during catalog sync.
	DefaultDNSAIEndpointsURL = "https://raw.githubusercontent.com/confeden/DNS-AI/main/endpoints.json"

	// BuiltinDNSAISerial is the endpoints.json serial number matching the compiled-in DNS-AI fallback IPs.
	BuiltinDNSAISerial   = 10
	dnsAIRefreshInterval = 24 * time.Hour
	dnsAICheckInterval   = 1 * time.Hour
)

// DNSAIEndpointsManifest models the upstream DNS-AI endpoints.json payload.
type DNSAIEndpointsManifest struct {
	Serial int      `json:"serial"`
	V4     []string `json:"v4"`
	V6     []string `json:"v6"`
}

// DNSAIEndpointsCache stores validated DNS-AI bootstrap IPs and fetch metadata on disk.
type DNSAIEndpointsCache struct {
	Serial    int       `json:"serial"`
	V4        []string  `json:"v4"`
	V6        []string  `json:"v6"`
	FetchedAt time.Time `json:"fetched_at"`
}

// DNSCatalog models dns/providers.json for embedded defaults and remote sync.
type DNSCatalog struct {
	Version   int               `json:"version"`
	Updated   string            `json:"updated"`
	FeedURL   string            `json:"feed_url,omitempty"`
	Providers []DNSProviderSpec `json:"providers"`
}

// CatalogSyncStats reports changes produced by SyncCatalogProviders.
type CatalogSyncStats struct {
	Added   int
	Updated int
	Removed int
}

// DNSProbeStatus classifies live verification outcomes for a DNS provider.
type DNSProbeStatus string

const (
	ProbeSub     DNSProbeStatus = "sub"
	ProbeDirect  DNSProbeStatus = "direct"
	ProbeTLSErr  DNSProbeStatus = "tls_err"
	ProbeCaptcha DNSProbeStatus = "captcha"
	ProbeErr     DNSProbeStatus = "err"
)

var ErrGoogleCaptcha = errors.New("google captcha block (/sorry/)")

// DNSProbeHostResult captures resolution and TLS check details for a single gate hostname.
type DNSProbeHostResult struct {
	Host        string
	IPs         []string
	Substituted bool
	TLSOk       bool
	Err         string
}

// DNSProbeResult summarizes a live verification pass for one DNS provider.
type DNSProbeResult struct {
	Key       string
	Name      string
	Kind      string
	Target    string
	Status    DNSProbeStatus
	LatencyMs int64
	Summary   string
	Hosts     []DNSProbeHostResult
}

// ProbeOptions configures live DNS provider verification.
type ProbeOptions struct {
	Hosts          []string
	ReferenceAddrs []string
	Timeout        time.Duration
	DialTLSCheck   func(ctx context.Context, ip, serverName string) error
	Pool           *ResolverPool
}

// ProviderSyncKey returns a canonical identifier used to correlate providers across reordering and config updates.
func ProviderSyncKey(sp DNSProviderSpec) string {
	return strings.ToLower(strings.TrimSpace(sp.Kind) + "|" + strings.TrimSuffix(strings.TrimSpace(sp.Target), "/"))
}

// EmbeddedCatalog parses the repository DNS catalog compiled into the binary.
func EmbeddedCatalog() DNSCatalog {
	cat, err := ParseCatalog(dnslist.ProvidersJSON)
	if err != nil {
		return DNSCatalog{}
	}
	return cat
}

// ParseCatalog unmarshals and validates a repository providers.json manifest
// or a plain-text newline-delimited endpoint list from an external feed.
func ParseCatalog(raw []byte) (DNSCatalog, error) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(string(raw), "\xef\xbb\xbf"))
	if trimmed == "" {
		return DNSCatalog{}, errors.New("dns catalog is empty")
	}

	var cat DNSCatalog
	seen := make(map[string]bool)
	var valid []DNSProviderSpec

	if strings.HasPrefix(trimmed, "{") {
		if err := json.Unmarshal([]byte(trimmed), &cat); err != nil {
			return DNSCatalog{}, fmt.Errorf("parse dns catalog: %w", err)
		}
		cat.FeedURL = strings.TrimSpace(cat.FeedURL)
		for _, p := range cat.Providers {
			normKind := strings.ToLower(strings.TrimSpace(p.Kind))
			if normKind != DNSKindDoH && normKind != DNSKindDoT && normKind != DNSKindUDP {
				continue
			}
			target := strings.TrimSpace(p.Target)
			if normKind == DNSKindDoH {
				target = CleanEndpoint(target)
			}
			if target == "" {
				continue
			}
			name := strings.TrimSpace(p.Name)
			if name == "" {
				name = target
			}
			spec := DNSProviderSpec{
				Name:        name,
				Kind:        normKind,
				Target:      target,
				FallbackIPs: append([]string(nil), p.FallbackIPs...),
				Enabled:     p.Enabled,
				Source:      DNSSourceCatalog,
			}
			key := ProviderSyncKey(spec)
			if seen[key] {
				continue
			}
			seen[key] = true
			valid = append(valid, spec)
		}
		if len(valid) == 0 && cat.FeedURL == "" {
			return DNSCatalog{}, errors.New("dns catalog contains no valid providers")
		}
		cat.Providers = valid
		return cat, nil
	}

	// Plain-text feed fallback: one entry per line (comments with #, ;, or // ignored).
	for _, line := range strings.Split(trimmed, "\n") {
		s := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, ";") || strings.HasPrefix(s, "//") {
			continue
		}
		spec, err := ParseDNSProviderInput(s)
		if err != nil {
			continue
		}
		spec.Enabled = false
		spec.Source = DNSSourceCatalog
		key := ProviderSyncKey(spec)
		if seen[key] {
			continue
		}
		seen[key] = true
		valid = append(valid, spec)
	}
	if len(valid) == 0 {
		return DNSCatalog{}, errors.New("dns catalog contains no valid providers")
	}
	return DNSCatalog{Version: 1, Providers: valid}, nil
}

// FetchRepoCatalog downloads and parses the latest DNS catalog from GitHub (or a custom feed URL).
func FetchRepoCatalog(ctx context.Context, catalogURL, dnsAIEndpointsURL string) (DNSCatalog, error) {
	catalogURL = strings.TrimSpace(catalogURL)
	if catalogURL == "" {
		catalogURL = DefaultRepoCatalogURL
	}
	fetchCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 6 * time.Second}
	cat, err := fetchAndParseCatalog(fetchCtx, client, catalogURL)
	if err != nil {
		return DNSCatalog{}, err
	}

	// Optional 1-hop delegation when a catalog points feed_url to an external collector repo.
	if cat.FeedURL != "" && !strings.EqualFold(cat.FeedURL, catalogURL) {
		if subCat, subErr := fetchAndParseCatalog(fetchCtx, client, cat.FeedURL); subErr == nil && len(subCat.Providers) > 0 {
			cat = subCat
		} else if len(cat.Providers) == 0 {
			if subErr != nil {
				return DNSCatalog{}, subErr
			}
			return DNSCatalog{}, errors.New("delegated dns feed contains no valid providers")
		}
	}

	if dnsAIEndpointsURL == "" && strings.EqualFold(catalogURL, DefaultRepoCatalogURL) {
		dnsAIEndpointsURL = DefaultDNSAIEndpointsURL
	}
	if dnsAIEndpointsURL != "" {
		applyLiveDNSAINodes(fetchCtx, client, dnsAIEndpointsURL, &cat)
	}
	return cat, nil
}

func fetchAndParseCatalog(ctx context.Context, client *http.Client, targetURL string) (DNSCatalog, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return DNSCatalog{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return DNSCatalog{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return DNSCatalog{}, fmt.Errorf("catalog HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return DNSCatalog{}, err
	}
	return ParseCatalog(raw)
}

// IsPublicIP reports whether ip is a globally routeable unicast IP,
// rejecting loopback, private, link-local, unspecified, multicast, 0.0.0.0/8, and FakeIP (198.18.0.0/15) ranges.
func IsPublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		// Reject RFC 2544 benchmarking / TUN FakeIP range (198.18.0.0/15) and 0.0.0.0/8.
		if v4[0] == 0 || (v4[0] == 198 && (v4[1]&0xfe) == 18) {
			return false
		}
	}
	return true
}

// ParseDNSAIEndpoints validates a DNS-AI endpoints.json payload against minSerial and filters for public IPv4/IPv6 addresses.
func ParseDNSAIEndpoints(raw []byte, minSerial int) (DNSAIEndpointsCache, error) {
	var ep DNSAIEndpointsManifest
	if err := json.Unmarshal(raw, &ep); err != nil {
		return DNSAIEndpointsCache{}, fmt.Errorf("parse endpoints manifest: %w", err)
	}
	if ep.Serial <= 0 || ep.Serial < minSerial {
		return DNSAIEndpointsCache{}, fmt.Errorf("stale or invalid endpoints serial %d (min %d)", ep.Serial, minSerial)
	}

	seen := make(map[string]bool)
	var validV4, validV6 []string
	for _, s := range ep.V4 {
		ip := net.ParseIP(strings.TrimSpace(s))
		if ip == nil || ip.To4() == nil || !IsPublicIP(ip) {
			continue
		}
		str := ip.String()
		if !seen[str] {
			seen[str] = true
			validV4 = append(validV4, str)
		}
	}
	for _, s := range ep.V6 {
		ip := net.ParseIP(strings.TrimSpace(s))
		if ip == nil || ip.To4() != nil || ip.To16() == nil || !IsPublicIP(ip) {
			continue
		}
		str := ip.String()
		if !seen[str] {
			seen[str] = true
			validV6 = append(validV6, str)
		}
	}
	if len(validV4) == 0 && len(validV6) == 0 {
		return DNSAIEndpointsCache{}, errors.New("endpoints manifest contains no valid public IPs")
	}

	return DNSAIEndpointsCache{
		Serial:    ep.Serial,
		V4:        validV4,
		V6:        validV6,
		FetchedAt: time.Now().UTC(),
	}, nil
}

func (c DNSAIEndpointsCache) allIPs() []string {
	out := make([]string, 0, len(c.V4)+len(c.V6))
	out = append(out, c.V4...)
	out = append(out, c.V6...)
	return out
}

// DNSAIEndpointsCachePath returns the OS-appropriate path for cached DNS-AI endpoints.
func DNSAIEndpointsCachePath() (string, error) {
	dir, err := hostenv.AppConfigDir(hostenv.AppDirName)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "dns_ai_endpoints.json"), nil
}

// LoadDNSAIEndpointsCache loads and validates a cached DNS-AI endpoints file from disk.
func LoadDNSAIEndpointsCache(path string) (DNSAIEndpointsCache, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return DNSAIEndpointsCache{}, err
	}
	var c DNSAIEndpointsCache
	if err := json.Unmarshal(raw, &c); err != nil {
		return DNSAIEndpointsCache{}, err
	}
	parsed, err := ParseDNSAIEndpoints(raw, BuiltinDNSAISerial)
	if err != nil {
		return DNSAIEndpointsCache{}, err
	}
	parsed.FetchedAt = c.FetchedAt
	return parsed, nil
}

// SaveDNSAIEndpointsCache atomically persists the DNS-AI endpoints cache to disk.
func SaveDNSAIEndpointsCache(path string, cache DNSAIEndpointsCache) error {
	if path == "" {
		return errors.New("empty endpoints cache path")
	}
	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return hostenv.WriteFileAtomic(path, data, 0644, nil)
}

// FetchDNSAIEndpoints downloads and validates the latest DNS-AI endpoints manifest.
func FetchDNSAIEndpoints(ctx context.Context, client *http.Client, endpointsURL string, minSerial int) (DNSAIEndpointsCache, error) {
	if strings.TrimSpace(endpointsURL) == "" {
		endpointsURL = DefaultDNSAIEndpointsURL
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	subCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(subCtx, http.MethodGet, endpointsURL, nil)
	if err != nil {
		return DNSAIEndpointsCache{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return DNSAIEndpointsCache{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return DNSAIEndpointsCache{}, fmt.Errorf("endpoints HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return DNSAIEndpointsCache{}, err
	}
	return ParseDNSAIEndpoints(raw, minSerial)
}

// RefreshDNSAIEndpoints loads cached endpoints, refreshes from endpointsURL if older than 24h (or uncached),
// persists valid updates, and applies them to the ResolverPool.
func (p *ResolverPool) RefreshDNSAIEndpoints(ctx context.Context, cachePath, endpointsURL string) (DNSAIEndpointsCache, bool, error) {
	if p == nil {
		return DNSAIEndpointsCache{}, false, errors.New("nil resolver pool")
	}
	if cachePath == "" {
		var err error
		cachePath, err = DNSAIEndpointsCachePath()
		if err != nil {
			cachePath = ""
		}
	}

	minSerial := BuiltinDNSAISerial
	var cached DNSAIEndpointsCache
	haveCache := false
	if cachePath != "" {
		if c, err := LoadDNSAIEndpointsCache(cachePath); err == nil {
			cached = c
			haveCache = true
			if c.Serial > minSerial {
				minSerial = c.Serial
			}
			p.ApplyDNSAIFallbacks(c.allIPs())
		}
	}

	if haveCache && !cached.FetchedAt.IsZero() && time.Since(cached.FetchedAt) < dnsAIRefreshInterval {
		return cached, false, nil
	}

	fresh, err := FetchDNSAIEndpoints(ctx, nil, endpointsURL, minSerial)
	if err != nil {
		return cached, false, err
	}
	p.ApplyDNSAIFallbacks(fresh.allIPs())
	if cachePath != "" {
		_ = SaveDNSAIEndpointsCache(cachePath, fresh)
	}
	return fresh, true, nil
}

// StartDNSAIRefresh runs an immediate cache check/refresh and keeps DNS-AI endpoints refreshed every 24h until ctx is cancelled.
func (p *ResolverPool) StartDNSAIRefresh(ctx context.Context, cachePath, endpointsURL string) {
	if p == nil {
		return
	}
	go func() {
		_, _, _ = p.RefreshDNSAIEndpoints(ctx, cachePath, endpointsURL)
		ticker := time.NewTicker(dnsAICheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _, _ = p.RefreshDNSAIEndpoints(ctx, cachePath, endpointsURL)
			}
		}
	}()
}

func applyLiveDNSAINodes(ctx context.Context, client *http.Client, endpointsURL string, cat *DNSCatalog) {
	subCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	parsed, err := FetchDNSAIEndpoints(subCtx, client, endpointsURL, 1)
	if err != nil {
		return
	}
	ips := parsed.allIPs()
	if len(ips) == 0 {
		return
	}
	for i := range cat.Providers {
		if cat.Providers[i].Kind == DNSKindDoH && strings.EqualFold(CleanEndpoint(cat.Providers[i].Target), DohURL) {
			cat.Providers[i].FallbackIPs = ips
			break
		}
	}
}

// MergeCatalogProviders merges repository updates into existing providers while preserving user entries and Enabled choices.
func MergeCatalogProviders(existing, catalog []DNSProviderSpec) (merged []DNSProviderSpec, added int, updated int) {
	out, stats := SyncCatalogProviders(existing, nil, catalog)
	return out, stats.Added, stats.Updated
}

// SyncCatalogProviders synchronizes catalog entries against catalog while keeping all user-owned providers untouched.
// Retired entries marked with Source==DNSSourceCatalog that are absent from catalog are pruned, while user entries
// (Source==DNSSourceUser or present in userSaved) and untagged legacy entries are preserved intact.
func SyncCatalogProviders(existing, userSaved, catalog []DNSProviderSpec) (merged []DNSProviderSpec, stats CatalogSyncStats) {
	catByKey := make(map[string]DNSProviderSpec, len(catalog))
	for _, sp := range catalog {
		sp.Source = DNSSourceCatalog
		catByKey[ProviderSyncKey(sp)] = sp
	}

	userByKey := make(map[string]DNSProviderSpec, len(userSaved))
	for _, sp := range userSaved {
		sp.Source = DNSSourceUser
		userByKey[ProviderSyncKey(sp)] = sp
	}

	seen := make(map[string]bool, len(existing)+len(userSaved)+len(catalog))
	for _, cur := range existing {
		copySpec := DNSProviderSpec{
			Name:        cur.Name,
			Kind:        cur.Kind,
			Target:      cur.Target,
			FallbackIPs: append([]string(nil), cur.FallbackIPs...),
			Enabled:     cur.Enabled,
			Source:      cur.Source,
		}
		key := ProviderSyncKey(copySpec)
		if copySpec.Source == DNSSourceUser || userByKey[key].Target != "" {
			copySpec.Source = DNSSourceUser
			seen[key] = true
			merged = append(merged, copySpec)
			continue
		}
		if catEntry, ok := catByKey[key]; ok {
			if (copySpec.Source == DNSSourceCatalog && catEntry.Name != "" && copySpec.Name != catEntry.Name) ||
				!sameStringSlice(copySpec.FallbackIPs, catEntry.FallbackIPs) {
				if catEntry.Name != "" {
					copySpec.Name = catEntry.Name
				}
				copySpec.FallbackIPs = append([]string(nil), catEntry.FallbackIPs...)
				stats.Updated++
			}
			copySpec.Source = DNSSourceCatalog
			seen[key] = true
			merged = append(merged, copySpec)
			continue
		}
		if copySpec.Source == DNSSourceCatalog {
			stats.Removed++
			continue
		}
		// Legacy untagged entry (Source == "") not in catalog: preserve rather than drop user data.
		seen[key] = true
		merged = append(merged, copySpec)
	}

	for _, u := range userSaved {
		key := ProviderSyncKey(u)
		if seen[key] {
			continue
		}
		seen[key] = true
		merged = append(merged, DNSProviderSpec{
			Name:        u.Name,
			Kind:        u.Kind,
			Target:      u.Target,
			FallbackIPs: append([]string(nil), u.FallbackIPs...),
			Enabled:     u.Enabled,
			Source:      DNSSourceUser,
		})
	}

	for _, catEntry := range catalog {
		key := ProviderSyncKey(catEntry)
		if seen[key] {
			continue
		}
		seen[key] = true
		merged = append(merged, DNSProviderSpec{
			Name:        catEntry.Name,
			Kind:        catEntry.Kind,
			Target:      catEntry.Target,
			FallbackIPs: append([]string(nil), catEntry.FallbackIPs...),
			Enabled:     catEntry.Enabled,
			Source:      DNSSourceCatalog,
		})
		stats.Added++
	}
	return merged, stats
}

func sameStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ProbeProviders tests every provider in list against reference resolvers and verifies TLS reachability on substituted IPs.
func ProbeProviders(ctx context.Context, list []DNSProviderSpec, opts ProbeOptions) []DNSProbeResult {
	hosts := opts.Hosts
	if len(hosts) == 0 {
		hosts = []string{"daily-cloudcode-pa.googleapis.com", "cloudcode-pa.googleapis.com"}
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 4 * time.Second
	}
	pool := opts.Pool
	if pool == nil {
		pool = NewResolverPool("", "")
	}
	refAddrs := opts.ReferenceAddrs
	if refAddrs == nil {
		refAddrs = pool.ReferenceAddrs
	}
	tlsCheck := opts.DialTLSCheck
	if tlsCheck == nil {
		tlsCheck = defaultTLSProbeCheck
	}

	// Query reference IPs once per target host before probing candidates.
	refByHost := make(map[string]map[string]bool, len(hosts))
	var refMu sync.Mutex
	var refWG sync.WaitGroup
	for _, host := range hosts {
		refSet := make(map[string]bool)
		refByHost[host] = refSet
		for _, rAddr := range refAddrs {
			refWG.Add(1)
			go func(h, target string) {
				defer refWG.Done()
				rCtx, rCancel := context.WithTimeout(ctx, 1800*time.Millisecond)
				ans, err := pool.queryUDP(rCtx, target, h)
				rCancel()
				if err != nil {
					return
				}
				refMu.Lock()
				for _, ip := range ans.ips {
					if !dpiStubIPs[ip] && IsPublicRouteableIP(ip) {
						refByHost[h][ip] = true
					}
				}
				refMu.Unlock()
			}(host, rAddr)
		}
	}
	refWG.Wait()

	out := make([]DNSProbeResult, len(list))
	var wg sync.WaitGroup
	for idx, sp := range list {
		wg.Add(1)
		go func(i int, spec DNSProviderSpec) {
			defer wg.Done()
			started := time.Now()
			res := DNSProbeResult{
				Key:    ProviderSyncKey(spec),
				Name:   spec.Name,
				Kind:   spec.Kind,
				Target: spec.Target,
				Status: ProbeErr,
			}
			var (
				subOKHosts  []string
				firstTLSErr string
				firstErr    string
				anyDirect   bool
			)
			for _, h := range hosts {
				pCtx, cancel := context.WithTimeout(ctx, timeout)
				ans, err := pool.queryProvider(pCtx, spec, h)
				cancel()
				hr := DNSProbeHostResult{Host: h}
				if err != nil || len(ans.ips) == 0 {
					if err != nil {
						hr.Err = err.Error()
					} else {
						hr.Err = "no A records"
					}
					if firstErr == "" {
						firstErr = hr.Err
					}
					res.Hosts = append(res.Hosts, hr)
					continue
				}
				var cleanIPs []string
				for _, ip := range ans.ips {
					if !dpiStubIPs[ip] && IsPublicRouteableIP(ip) {
						cleanIPs = append(cleanIPs, ip)
					}
				}
				if len(cleanIPs) == 0 {
					hr.Err = "ISP DPI stub or non-routeable IP"
					if firstErr == "" {
						firstErr = hr.Err
					}
					res.Hosts = append(res.Hosts, hr)
					continue
				}
				hr.IPs = cleanIPs
				refSet := refByHost[h]
				subIPs, isSub := filterSubstitutedIPs(cleanIPs, refSet)
				hr.Substituted = isSub
				if hr.Substituted {
					hr.IPs = subIPs
					var lastTLSErr error
					limit := len(subIPs)
					if limit > 2 {
						limit = 2
					}
					for _, ip := range subIPs[:limit] {
						tCtx, tCancel := context.WithTimeout(ctx, 2500*time.Millisecond)
						tErr := tlsCheck(tCtx, ip, h)
						tCancel()
						if tErr == nil {
							hr.TLSOk = true
							break
						}
						lastTLSErr = tErr
					}
					if hr.TLSOk {
						subOKHosts = append(subOKHosts, shortGateLabel(h))
					} else if lastTLSErr != nil {
						hr.Err = lastTLSErr.Error()
						if firstTLSErr == "" {
							firstTLSErr = hr.Err
						}
					}
				} else {
					anyDirect = true
				}
				res.Hosts = append(res.Hosts, hr)
			}
			res.LatencyMs = time.Since(started).Milliseconds()
			switch {
			case len(subOKHosts) > 0:
				res.Status = ProbeSub
				res.Summary = strings.Join(subOKHosts, ",")
			case strings.Contains(firstTLSErr, "captcha"):
				res.Status = ProbeCaptcha
				res.Summary = firstTLSErr
			case firstTLSErr != "":
				res.Status = ProbeTLSErr
				res.Summary = firstTLSErr
			case anyDirect:
				res.Status = ProbeDirect
			default:
				res.Status = ProbeErr
				res.Summary = firstErr
			}
			out[i] = res
		}(idx, sp)
	}
	wg.Wait()
	return out
}

func shortGateLabel(host string) string {
	host = strings.TrimSuffix(host, ".googleapis.com")
	if host == "daily-cloudcode-pa" {
		return "daily"
	}
	if host == "cloudcode-pa" {
		return "cloudcode"
	}
	return host
}

func defaultTLSProbeCheck(ctx context.Context, ip, serverName string) error {
	d := &net.Dialer{Timeout: 2500 * time.Millisecond}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, "443"))
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	tlsConn := tls.Client(conn, &tls.Config{
		ServerName: serverName,
		MinVersion: tls.VersionTLS12,
	})
	if dl, ok := ctx.Deadline(); ok {
		_ = tlsConn.SetDeadline(dl)
	} else {
		_ = tlsConn.SetDeadline(time.Now().Add(2500 * time.Millisecond))
	}
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = tlsConn.Close()
		return err
	}

	// Send a lightweight HTTP request to verify the substituted IP is not returning a Google Captcha /sorry/ block.
	req := fmt.Sprintf("HEAD / HTTP/1.1\r\nHost: %s\r\nUser-Agent: agpatcher\r\nConnection: close\r\n\r\n", serverName)
	if _, wErr := io.WriteString(tlsConn, req); wErr == nil {
		buf := make([]byte, 1024)
		n, _ := tlsConn.Read(buf)
		if n > 0 {
			respSnippet := strings.ToLower(string(buf[:n]))
			if strings.Contains(respSnippet, "/sorry/") || strings.Contains(respSnippet, "recaptcha") {
				_ = tlsConn.Close()
				return ErrGoogleCaptcha
			}
		}
	}
	_ = tlsConn.Close()
	return nil
}
