// Package diagnose provides modular per-language syntax and semantic error checkers.
package diagnose

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"kancil/server/modules/workspace/model"
)

// Request carries editor buffer context for syntax/type error checking.
type Request struct {
	Root       string
	ActivePath string
	FilePath   string
	Ext        string
	Content    string
}

// Handler returns diagnostics for a given language buffer.
type Handler func(ctx context.Context, req Request) []model.CodeDiagnosticDTO

var registry = make(map[string]Handler)

// Register binds a diagnostic Handler to one or more lowercase extensions or filenames.
func Register(keys []string, fn Handler) {
	for _, k := range keys {
		registry[strings.ToLower(k)] = fn
	}
}

// Diagnose runs the registered checker for filePath and always returns a non-nil slice.
func Diagnose(ctx context.Context, root, activePath, filePath, content string) []model.CodeDiagnosticDTO {
	if strings.TrimSpace(content) == "" {
		return []model.CodeDiagnosticDTO{}
	}
	base := strings.ToLower(filepath.Base(strings.TrimSpace(filePath)))
	ext := strings.ToLower(filepath.Ext(base))
	req := Request{
		Root:       root,
		ActivePath: activePath,
		FilePath:   filePath,
		Ext:        ext,
		Content:    content,
	}

	if fn, ok := registry[ext]; ok {
		res := fn(ctx, req)
		if res == nil {
			return []model.CodeDiagnosticDTO{}
		}
		return res
	}
	if fn, ok := registry[base]; ok {
		res := fn(ctx, req)
		if res == nil {
			return []model.CodeDiagnosticDTO{}
		}
		return res
	}
	return []model.CodeDiagnosticDTO{}
}

type delimToken struct {
	ch   byte
	line int
	col  int
}

func matchingClose(open byte) byte {
	switch open {
	case '(':
		return ')'
	case '[':
		return ']'
	case '{':
		return '}'
	default:
		return 0
	}
}

// CheckBalancedDelimiters catches unmatched (), [], {} and unclosed double-quoted strings in brace languages.
func CheckBalancedDelimiters(content, source string) []model.CodeDiagnosticDTO {
	var stack []delimToken
	var diags []model.CodeDiagnosticDTO
	inBlockComment := false
	lines := strings.Split(content, "\n")

	for lineIdx, ln := range lines {
		lineNum := lineIdx + 1
		inString := byte(0)
		escaped := false

		for i := 0; i < len(ln); i++ {
			c := ln[i]
			col := i + 1

			if inBlockComment {
				if c == '*' && i+1 < len(ln) && ln[i+1] == '/' {
					inBlockComment = false
					i++
				}
				continue
			}

			if inString != 0 {
				if escaped {
					escaped = false
					continue
				}
				if c == '\\' {
					escaped = true
					continue
				}
				if c == inString {
					inString = 0
				}
				continue
			}

			if c == '/' && i+1 < len(ln) {
				if ln[i+1] == '/' {
					break
				}
				if ln[i+1] == '*' {
					inBlockComment = true
					i++
					continue
				}
			}

			if c == '"' {
				inString = c
				continue
			}

			switch c {
			case '(', '[', '{':
				stack = append(stack, delimToken{ch: c, line: lineNum, col: col})
			case ')', ']', '}':
				if len(stack) == 0 {
					diags = append(diags, model.CodeDiagnosticDTO{
						Line:      lineNum,
						Column:    col,
						EndColumn: col + 1,
						Severity:  "error",
						Message:   fmt.Sprintf("Unmatched '%c'", c),
						Source:    source,
					})
					if len(diags) >= 15 {
						return diags
					}
					continue
				}
				top := stack[len(stack)-1]
				if matchingClose(top.ch) != c {
					diags = append(diags, model.CodeDiagnosticDTO{
						Line:      lineNum,
						Column:    col,
						EndColumn: col + 1,
						Severity:  "error",
						Message:   fmt.Sprintf("Expected '%c' before '%c'", matchingClose(top.ch), c),
						Source:    source,
					})
					if len(diags) >= 15 {
						return diags
					}
				} else {
					stack = stack[:len(stack)-1]
				}
			}
		}

		if inString != 0 {
			diags = append(diags, model.CodeDiagnosticDTO{
				Line:      lineNum,
				Column:    1,
				EndColumn: max(len(ln), 2),
				Severity:  "error",
				Message:   "Unterminated string literal",
				Source:    source,
			})
			if len(diags) >= 15 {
				return diags
			}
		}
	}

	for _, unclosed := range stack {
		diags = append(diags, model.CodeDiagnosticDTO{
			Line:      unclosed.line,
			Column:    unclosed.col,
			EndColumn: unclosed.col + 1,
			Severity:  "error",
			Message:   fmt.Sprintf("Unclosed '%c'", unclosed.ch),
			Source:    source,
		})
		if len(diags) >= 15 {
			break
		}
	}

	if diags == nil {
		return []model.CodeDiagnosticDTO{}
	}
	return diags
}
