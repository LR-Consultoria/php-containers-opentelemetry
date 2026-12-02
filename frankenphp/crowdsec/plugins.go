// Extra Caddy modules compiled into the "frankenphp-crowdsec" variant.
//
// This file is copied next to FrankenPHP's own caddy/frankenphp/main.go in the
// upstream builder image, so the resulting binary keeps every module of the
// official build and only adds the ones imported below.
package main

import (
	// Global "crowdsec" app (Local API client, streaming decisions).
	_ "github.com/hslatman/caddy-crowdsec-bouncer/crowdsec"
	// "crowdsec" HTTP handler: blocks requests from IPs with active decisions.
	_ "github.com/hslatman/caddy-crowdsec-bouncer/http"
	// "appsec" HTTP handler: forwards requests to the CrowdSec AppSec component (WAF).
	_ "github.com/hslatman/caddy-crowdsec-bouncer/appsec"
)
