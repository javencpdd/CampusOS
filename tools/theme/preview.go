package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"html/template"

	"github.com/campusos/CampusOS/sdk/theme"
)

// The standalone kit sets these from its compiled-in Vue reader. A source
// build without Node renders a static light/dark proof using the same
// validated document. Package data cannot add executable markup.
var readerJS, readerCSS string

//go:embed preview.html
var page string

func render(p theme.Pack, data []byte) ([]byte, error) {
	view, err := template.New("preview").Parse(page)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256([]byte(readerJS))
	info := struct {
		Pack                theme.Pack
		Document, Integrity string
		JS                  template.JS
		CSS                 template.CSS
		Modes               []string
	}{
		p, base64.StdEncoding.EncodeToString(data), base64.StdEncoding.EncodeToString(hash[:]),
		template.JS(readerJS), template.CSS(readerCSS), []string{"light", "dark"},
	}
	var buf bytes.Buffer
	if err = view.Execute(&buf, info); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
