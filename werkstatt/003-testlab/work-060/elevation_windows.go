//go:build windows && !citest

package main

// The desktop refuses to run elevated; only single jobs get administrator
// rights. The "citest" build tag exists for hosted test runners, which are
// always elevated.
const allowElevatedHost = false
