package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

type display struct {
	width int
	color bool
}

func terminal(out io.Writer) display {
	f, ok := out.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return display{}
	}
	width, _, _ := term.GetSize(int(f.Fd()))
	if width <= 0 {
		width = 80
	}
	_, noColor := os.LookupEnv("NO_COLOR")
	return display{width: width, color: !noColor && os.Getenv("TERM") != "dumb"}
}

func (d display) style(code, text string) string {
	if !d.color || code == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func (d display) status(value string) string {
	var code string
	switch strings.ToUpper(value) {
	case "PAID", "DELIVERED", "ACTIVE":
		code = "32"
	case "SHIPPED", "IN_TRANSIT", "FULFILLING", "LABEL_CREATED":
		code = "36"
	case "PENDING_PAYMENT", "RETURNED", "REFUNDED":
		code = "33"
	case "FAILED", "CANCELLED":
		code = "31"
	}
	return d.style(code, value)
}

func (d display) mode(value string) string {
	if d.width == 0 {
		return value
	}
	if value == "live" {
		return d.style("1;33", "LIVE")
	}
	return d.style("1;36", "TEST")
}

func (d display) heading(w io.Writer, title, mode string) {
	if d.width == 0 {
		fmt.Fprintln(w, "Mode:", mode)
		return
	}
	fmt.Fprintf(w, "%s  %s\n\n", d.style("1", title), d.mode(mode))
}

func (d display) fields(w io.Writer, fields ...[2]string) {
	width := 0
	for _, field := range fields {
		width = max(width, len(field[0]))
	}
	for _, field := range fields {
		label, value := field[0], field[1]
		if label == "Status" {
			value = d.status(value)
		}
		if label == "Mode" {
			value = d.mode(value)
		}
		fmt.Fprintf(w, "%s  %s\n", d.style("1", fmt.Sprintf("%-*s", width, label)), value)
	}
}

func (d display) table(w io.Writer, headers []string, rows [][]string) {
	labelWidth := 0
	for _, label := range headers {
		labelWidth = max(labelWidth, len(label))
	}
	widths := make([]int, len(headers))
	measure := func(row []string) {
		for i, s := range row {
			widths[i] = max(widths[i], utf8.RuneCountInString(s))
		}
	}
	measure(headers)
	for _, row := range rows {
		measure(row)
	}
	total := 2 * (len(headers) - 1)
	for _, n := range widths {
		total += n
	}
	stacked := d.width > 0 && total > d.width
	if !stacked {
		for i, h := range headers {
			if i > 0 {
				fmt.Fprint(w, "  ")
			}
			if i < len(headers)-1 {
				h = fmt.Sprintf("%-*s", widths[i], h)
			}
			fmt.Fprint(w, d.style("1", h))
		}
		fmt.Fprintln(w)
	}
	for r, row := range rows {
		if stacked && r > 0 {
			fmt.Fprintln(w)
		}
		for i, value := range row {
			pad := widths[i] - utf8.RuneCountInString(value)
			if headers[i] == "STATUS" {
				value = d.status(value)
			}
			if stacked {
				if labelWidth+2+utf8.RuneCountInString(value) > d.width {
					fmt.Fprintf(w, "%s\n%s\n", d.style("1", headers[i]), value)
				} else {
					fmt.Fprintf(w, "%s  %s\n", d.style("1", fmt.Sprintf("%-*s", labelWidth, headers[i])), value)
				}
				continue
			}
			fmt.Fprint(w, value)
			if i < len(row)-1 {
				fmt.Fprint(w, strings.Repeat(" ", pad+2))
			}
		}
		if !stacked {
			fmt.Fprintln(w)
		}
	}
}

func (d display) next(w io.Writer, cursor string) {
	if cursor == "" {
		return
	}
	if d.width > 0 {
		fmt.Fprintln(w)
	}
	hint := "--after " + cursor
	if d.width > 0 && len("Next page: ")+len(hint) > d.width {
		fmt.Fprintln(w, "Next page:")
		fmt.Fprintln(w, d.style("36", hint))
		return
	}
	fmt.Fprintln(w, "Next page:", d.style("36", hint))
}
