// Package syschecks is the official Go client for the Syschecks API —
// monitoring, incidents, on-call, status pages, playbooks and more.
//
// Create a client with a personal access token and call endpoints through
// their resource namespace:
//
//	sc, err := syschecks.New("https://api.syschecks.com", "sk_...")
//	if err != nil {
//		log.Fatal(err)
//	}
//	check, err := sc.Checks.GetCheckDetails(ctx, 42)
//
// Path parameters are positional; query filters and request bodies are passed
// as typed values from the models package. An unexpected HTTP status is
// returned as *Error.
//
// The typed core in the models package is generated from the curated OpenAPI
// spec; the resource facade in this package is generated on top of it. See
// scripts/generate.sh.
package syschecks
