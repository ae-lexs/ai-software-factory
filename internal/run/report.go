package run

import "io"

// Name is the report's file name (red stub).
func (r Report) Name() string { return "" }

// Write renders the report (red stub).
func (r Report) Write(w io.Writer) error { return nil }
