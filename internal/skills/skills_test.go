package skills

import (
	"context"
	"strings"
	"testing"
)

func TestNativeSkills(t *testing.T) {
	for _,tc:=range []struct{id,in,want string}{
		{"echo","你好 Cell","你好 Cell"},
		{"text.upper","hello 世界","HELLO 世界"},
		{"text.sha256","abc","ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
	}{
		got,err:=Execute(context.Background(),tc.id,tc.in)
		if err!=nil || got!=tc.want {t.Fatal(tc.id,got,err)}
	}
	for _,tc:=range []struct{id,in string}{{"unknown","x"},{"echo",""},{"echo",strings.Repeat("x",MaxText+1)},{"echo",string([]byte{255})}} {
		if _,err:=Execute(context.Background(),tc.id,tc.in);err==nil{t.Fatal("accepted invalid input")}
	}
	ctx,cancel:=context.WithCancel(context.Background());cancel()
	if _,err:=Execute(ctx,"echo","x");err==nil{t.Fatal("cancellation ignored")}
	got:=List();got[0].ID="changed"
	if !Valid("echo") || Valid("changed") {t.Fatal("registry mutated")}
}

func TestSelector(t *testing.T) {
	if id,err:=Selected(nil);err!=nil || id!="echo"{t.Fatal(id,err)}
	if id,err:=Selected(map[string]any{Selector:"text.upper"});err!=nil || id!="text.upper"{t.Fatal(id,err)}
	for _,v:=range []any{nil,123,"","unknown","../echo"} {
		if _,err:=Selected(map[string]any{Selector:v});err==nil{t.Fatal("accepted",v)}
	}
}
