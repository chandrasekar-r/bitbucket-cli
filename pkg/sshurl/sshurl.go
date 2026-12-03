// Package sshurl provides helpers for Bitbucket Cloud Git-over-SSH URLs.
//
// Bitbucket Cloud is separating SSH traffic from HTTPS traffic: Git over SSH
// moved from `bitbucket.org` to `ssh.bitbucket.org`. The legacy hostname is
// refused by Bitbucket after December 10, 2026, and brownouts that temporarily
// block it are already running.
//
//	legacy:  git@bitbucket.org:workspace/repo.git
//	current: git@ssh.bitbucket.org:workspace/repo.git
//
// HTTPS is unaffected — it stays on bitbucket.org.
package sshurl

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	// Host is the current Bitbucket Cloud SSH hostname.
	Host = "ssh.bitbucket.org"

	// LegacyHost is the retired Bitbucket Cloud SSH hostname. It is still
	// accepted when parsing a remote so that existing clones keep working,
	// but Bitbucket refuses it after December 10, 2026.
	LegacyHost = "bitbucket.org"

	// HostPattern is a regular-expression fragment matching both the current
	// and the legacy Bitbucket Cloud SSH hostnames.
	HostPattern = `(?:ssh\.)?bitbucket\.org`
)

// scpLikePattern matches Git's scp-like SSH syntax, e.g.
// `git@bitbucket.org:workspace/repo.git`. Git treats any `host:path` URL that
// is not a known scheme as SSH, and the `user@` part is what distinguishes a
// scp-like remote from a URL that carries an explicit (and possibly unsafe)
// scheme such as `ext::`.
var scpLikePattern = regexp.MustCompile(`^[A-Za-z0-9._~-]+@([A-Za-z0-9.-]+):(.+)$`)

// Normalize rewrites a Bitbucket SSH URL that points at the legacy
// bitbucket.org host so that it points at ssh.bitbucket.org instead.
//
// HTTPS URLs, non-Bitbucket hosts, and URLs that already use the current
// host are returned unchanged.
func Normalize(rawURL string) string {
	if rawURL == "" {
		return rawURL
	}

	// URL syntax: ssh://[user@]host[:port]/path
	if strings.Contains(rawURL, "://") {
		u, err := url.Parse(rawURL)
		if err != nil {
			return rawURL
		}
		if u.Scheme != "ssh" || u.Hostname() != LegacyHost {
			return rawURL
		}
		if port := u.Port(); port != "" {
			u.Host = Host + ":" + port
		} else {
			u.Host = Host
		}
		return u.String()
	}

	// scp-like syntax: [user@]host:path
	m := scpLikePattern.FindStringSubmatch(rawURL)
	if m == nil || m[1] != LegacyHost {
		return rawURL
	}
	return strings.Replace(rawURL, LegacyHost, Host, 1)
}

// IsSCPLike reports whether rawURL uses Git's scp-like SSH syntax
// (`user@host:path`), which carries no URL scheme.
func IsSCPLike(rawURL string) bool {
	return scpLikePattern.MatchString(rawURL)
}
