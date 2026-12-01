package cognition

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func mockSession(t *testing.T, reply func(request)(int,string)) (*Session, func() []request) {
	t.Helper()
	var mu sync.Mutex
	var requests []request
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		requests = append(requests, req)
		mu.Unlock()
		code, text := reply(req)
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{"choices":[]any{map[string]any{"message":map[string]string{"content":text}}}})
	}))
	t.Cleanup(s.Close)
	c, err := newClient(Config{BaseURL:s.URL+"/v1",APIKey:"test-only-secret"},s.Client().Transport)
	if err != nil {t.Fatal(err)}
	t.Cleanup(c.Close)
	return c.NewSession(), func() []request {
		mu.Lock()
		defer mu.Unlock()
		return append([]request(nil), requests...)
	}
}

func TestSessionHistoryAndFailure(t *testing.T) {
	s, requests := mockSession(t,func(r request)(int,string) {
		switch r.Messages[len(r.Messages)-1].Content {
		case "fail": return 503,"error"
		case "unsafe": return 200,"\x1b[2J"
		default: return 200,"你好"
		}
	})
	ctx:=context.Background()
	for _,in:=range []string{"first","second"}{
		if got,err:=s.Ask(ctx,in);err!=nil||got!="你好"{t.Fatal(got,err)}
	}
	r:=requests()
	if len(r)!=2 || len(r[1].Messages)!=4 || r[1].Messages[1]!=(message{"user","first"}) || r[1].Messages[2]!=(message{"assistant","你好"}) || r[1].Messages[3]!=(message{"user","second"}){t.Fatal(r)}
	for _,in:=range []string{"fail","unsafe","test-only-secret",""}{
		if _,err:=s.Ask(ctx,in);err==nil{t.Fatal("unexpected success")}
		if s.Turns()!=2{t.Fatal("history changed after failure")}
	}
	if len(requests())!=4{t.Fatal("invalid input was sent")}
	s.Reset()
	if _,err:=s.Ask(ctx,"new");err!=nil{t.Fatal(err)}
	r=requests()
	if len(r[4].Messages)!=2 || s.Turns()!=1{t.Fatal("reset failed")}
}

func TestSessionBoundedHistory(t *testing.T) {
	s,requests:=mockSession(t,func(request)(int,string){return 200,strings.Repeat("x",7000)})
	for i:=0;i<20;i++{
		if _,err:=s.Ask(context.Background(),fmt.Sprintf("%02d",i)+strings.Repeat("y",7000));err!=nil{t.Fatal(err)}
	}
	for _,r:=range requests(){
		if len(r.Messages)>maxTurns*2+2 || r.Messages[0].Role!="system"{t.Fatal("message count")}
		size:=0
		for i,m:=range r.Messages[1:]{
			size+=len(m.Content)
			want:="user";if i%2==1{want="assistant"}
			if m.Role!=want{t.Fatal("split pair")}
		}
		if size>historyBytes{t.Fatal("context budget exceeded")}
	}
	if s.Turns()>maxTurns{t.Fatal("too many turns")}
}

func TestConsoleCommandsAndRecovery(t *testing.T) {
	s,requests:=mockSession(t,func(r request)(int,string){
		if r.Messages[len(r.Messages)-1].Content=="fail"{return 429,"error"}
		return 200,"中文回复"
	})
	var out bytes.Buffer
	in:=strings.NewReader("/help\n\n你好\nfail\n继续\n/status\n/reset\n/unknown\n新话题\n/quit\nnot sent\n")
	if err:=Console(context.Background(),in,&out,s);err!=nil{t.Fatal(err)}
	r:=requests()
	if len(r)!=4 || len(r[2].Messages)!=4 || len(r[3].Messages)!=2{t.Fatal("invalid console history")}
	for _,want:=range []string{"中文回复","context unchanged","Retained turns: 2","Context cleared.","Unknown command","Bye."}{
		if !strings.Contains(out.String(),want){t.Fatal("missing",want)}
	}
	if err:=Console(context.Background(),strings.NewReader(""),&out,s);err!=nil{t.Fatal("EOF",err)}
}
