package parser

import (
    "bytes"
    "github.com/ledongthuc/pdf"
)

func ExtractTextFromPDF(path string) (string, error) {
    f, r, err := pdf.Open(path)
    if err != nil {
        return "", err
    }
    defer f.Close()

    var buf bytes.Buffer

    totalPage := r.NumPage()
    for i := 1; i <= totalPage; i++ {
        p := r.Page(i)
        if p.V.IsNull() {
            continue
        }

        text, err := p.GetPlainText(nil)
        if err != nil {
            return "", err
        }

        buf.WriteString(text)
    }

    return buf.String(), nil
}