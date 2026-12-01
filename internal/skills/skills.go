// Package skills is the deterministic, bounded native skill registry.
package skills

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"
)

const MaxText = 8192
const Selector = "https://github.com/agent-network-cell/agent-cell/skills/selector/v1"

type Skill struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	Example string `json:"example"`
}

type entry struct {
	Skill
	run func(string) string
}

var registry = []entry{
	{Skill{"echo","Echo","Return text unchanged.","Hello, Cell!"},func(s string) string {return s}},
	{Skill{"text.upper","Uppercase","Convert Unicode text to uppercase.","hello"},strings.ToUpper},
	{Skill{"text.sha256","SHA-256","Return lowercase SHA-256 hex of UTF-8 text.","hello"},func(s string) string {h:=sha256.Sum256([]byte(s));return hex.EncodeToString(h[:])}},
}

func List() []Skill {
	out:=make([]Skill,0,len(registry))
	for _,e:=range registry {out=append(out,e.Skill)}
	return out
}

func Valid(id string) bool {
	for _,e:=range registry {if e.ID==id {return true}}
	return false
}

// Selected defaults legacy messages to Echo. Invalid explicit selectors fail closed.
func Selected(metadata map[string]any) (string,error) {
	v,ok:=metadata[Selector]
	if !ok {return "echo",nil}
	id,ok:=v.(string)
	if !ok || !Valid(id) {return "",errors.New("invalid or unknown skill selector")}
	return id,nil
}

func Execute(ctx context.Context,id,input string)(string,error) {
	if err:=ctx.Err();err!=nil {return "",err}
	if len(input)==0 || len(input)>MaxText || !utf8.ValidString(input) {return "",errors.New("invalid text input")}
	for _,e:=range registry {
		if e.ID!=id {continue}
		out:=e.run(input)
		if len(out)>MaxText {return "",errors.New("skill output exceeds limit")}
		if err:=ctx.Err();err!=nil {return "",err}
		return out,nil
	}
	return "",errors.New("unknown skill")
}
