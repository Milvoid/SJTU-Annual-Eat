package main

import _ "embed"

//go:embed templates/report.html
var reportTemplate []byte

//go:embed templates/start.html
var startTemplate string
