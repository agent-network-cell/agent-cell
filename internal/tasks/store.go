// Package tasks implements a local, immutable task journal for native skills.
package tasks

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/agent-network-cell/agent-cell/internal/skills"
)

const maxRecord = 128 * 1024
const maxList = 100
const maxScan = 10000

var ErrConflict = errors.New("task ID already exists with different input")
var ErrClaimed = errors.New("task already claimed; refusing duplicate execution")

type Store struct { Dir string; Owner string }
type Request struct {
	ID string `json:"id"`
	Owner string `json:"owner"`
	Skill string `json:"skill"`
	Input string `json:"input"`
	TimeoutMS int64 `json:"timeout_ms"`
	Created time.Time `json:"created_at"`
}
type Claim struct {
	Action string `json:"action"`
	At time.Time `json:"at"`
}
type Result struct {
	State string `json:"state"`
	Output string `json:"output,omitempty"`
	Error string `json:"error,omitempty"`
	At time.Time `json:"at"`
}
type Task struct {
	Request Request `json:"request"`
	State string `json:"state"`
	Claim *Claim `json:"claim,omitempty"`
	Result *Result `json:"result,omitempty"`
}

func NewID() (string,error) {
	var b [16]byte
	if _,err:=rand.Read(b[:]);err!=nil{return "",err}
	return hex.EncodeToString(b[:]),nil
}
func validID(s string)bool{
	if len(s)!=32 || strings.ToLower(s)!=s{return false}
	_,err:=hex.DecodeString(s)
	return err==nil
}
func (s Store) path(id string)(string,error){
	if !validID(id){return "",errors.New("task ID must be 32 lowercase hexadecimal characters")}
	if len(s.Owner)!=71 || !strings.HasPrefix(s.Owner,"sha256:"){return "",errors.New("valid local owner required")}
	return filepath.Join(s.Dir,"tasks",id),nil
}
func validate(r Request)error{
	if !validID(r.ID)||!skills.Valid(r.Skill)||len(r.Input)==0||len(r.Input)>skills.MaxText||!utf8.ValidString(r.Input)||r.TimeoutMS<1||r.TimeoutMS>30000||r.Created.IsZero(){return errors.New("invalid task request")}
	return nil
}

// publish writes a complete synced file and installs it using an exclusive hard
// link. It never replaces a record, and never falls back to unsafe overwrites.
// Requires a local filesystem supporting hard links (e.g. NTFS, APFS, ext4).
func publish(dir,name string,v any)error{
	b,err:=json.Marshal(v)
	if err!=nil{return err}
	if len(b)>maxRecord{return errors.New("task record too large")}
	f,err:=os.CreateTemp(dir,".pending-")
	if err!=nil{return err}
	tmp:=f.Name()
	defer os.Remove(tmp)
	_,err=f.Write(b)
	if err==nil{err=f.Sync()}
	if e:=f.Close();err==nil{err=e}
	if err!=nil{return err}
	return os.Link(tmp,filepath.Join(dir,name))
}

func load(dir,name string,v any)error{
	f,err:=os.Open(filepath.Join(dir,name))
	if err!=nil{return err}
	defer f.Close()
	st,err:=f.Stat()
	if err!=nil{return err}
	if !st.Mode().IsRegular()||st.Size()>maxRecord{return errors.New("invalid task record file")}
	b,err:=io.ReadAll(io.LimitReader(f,maxRecord+1))
	if err!=nil{return err}
	if len(b)>maxRecord{return errors.New("task record too large")}
	if err=json.Unmarshal(b,v);err!=nil{return errors.New("malformed task record")}
	return nil
}

func (s Store) Submit(id,skill,input string,timeout time.Duration)(Task,error){
	dir,err:=s.path(id)
	if err!=nil{return Task{},err}
	if timeout<time.Millisecond||timeout>30*time.Second{return Task{},errors.New("timeout must be 1ms–30s")}
	r:=Request{ID:id,Owner:s.Owner,Skill:skill,Input:input,TimeoutMS:timeout.Milliseconds(),Created:time.Now().UTC()}
	if err=validate(r);err!=nil{return Task{},err}
	if err=os.MkdirAll(dir,0700);err!=nil{return Task{},err}
	err=publish(dir,"request.json",r)
	if err!=nil&&!errors.Is(err,os.ErrExist){return Task{},err}
	got,err:=s.Get(id)
	if err!=nil{return Task{},err}
	if got.Request.Skill!=skill||got.Request.Input!=input||got.Request.TimeoutMS!=r.TimeoutMS{return Task{},ErrConflict}
	return got,nil
}

func (s Store) Get(id string)(Task,error){
	dir,err:=s.path(id)
	if err!=nil{return Task{},err}
	var r Request
	if err=load(dir,"request.json",&r);err!=nil{return Task{},err}
	if validate(r)!=nil||r.ID!=id||r.Owner!=s.Owner{return Task{},errors.New("invalid task owner or request")}
	t:=Task{Request:r,State:"submitted"}
	var c Claim
	err=load(dir,"claim.json",&c)
	if errors.Is(err,os.ErrNotExist){return t,nil}
	if err!=nil{return Task{},err}
	if c.At.IsZero()||(c.Action!="run"&&c.Action!="cancel"){return Task{},errors.New("invalid claim")}
	t.Claim=&c
	if c.Action=="cancel"{t.State="canceled";return t,nil}
	t.State="running_or_interrupted"
	var result Result
	err=load(dir,"result.json",&result)
	if errors.Is(err,os.ErrNotExist){return t,nil}
	if err!=nil{return Task{},err}
	switch result.State{
	case "completed":
		if result.Error!=""||len(result.Output)>skills.MaxText{return Task{},errors.New("invalid result")}
	case "failed","timed_out","canceled":
		if result.Error==""||result.Output!=""{return Task{},errors.New("invalid failure")}
	default:return Task{},errors.New("invalid terminal state")
	}
	if result.At.IsZero(){return Task{},errors.New("missing result timestamp")}
	t.Result=&result
	t.State=result.State
	return t,nil
}

// Cancel wins only before an execution claim is published. A running or
// interrupted task is never silently reassigned or marked as not executed.
func (s Store) Cancel(id string)(Task,error){
	t,err:=s.Get(id)
	if err!=nil{return Task{},err}
	if t.State=="canceled"{return t,nil}
	if t.State!="submitted"{return t,ErrClaimed}
	dir,_:=s.path(id)
	if err=publish(dir,"claim.json",Claim{Action:"cancel",At:time.Now().UTC()});err!=nil{
		if errors.Is(err,os.ErrExist){
			t,e:=s.Get(id);if e!=nil{return Task{},e};if t.State=="canceled"{return t,nil};return t,ErrClaimed
		}
		return Task{},err
	}
	return s.Get(id)
}

func (s Store) Run(ctx context.Context,id string)(Task,error){
	return s.run(ctx,id,skills.Execute)
}
func (s Store) run(ctx context.Context,id string,execute func(context.Context,string,string)(string,error))(Task,error){
	t,err:=s.Get(id)
	if err!=nil{return Task{},err}
	if t.State!="submitted"{return t,ErrClaimed}
	if err=ctx.Err();err!=nil{return t,err}
	dir,_:=s.path(id)
	if err=publish(dir,"claim.json",Claim{Action:"run",At:time.Now().UTC()});err!=nil{
		if errors.Is(err,os.ErrExist){return Task{},ErrClaimed}
		return Task{},err
	}
	call,cancel:=context.WithTimeout(ctx,time.Duration(t.Request.TimeoutMS)*time.Millisecond)
	defer cancel()
	out,e:=execute(call,t.Request.Skill,t.Request.Input)
	if call.Err()!=nil{e=call.Err()}
	result:=Result{State:"completed",Output:out,At:time.Now().UTC()}
	if e!=nil{
		result.Output=""
		result.State="failed"
		result.Error="native skill execution failed"
		if errors.Is(e,context.DeadlineExceeded){result.State="timed_out";result.Error="task deadline exceeded"}
		if errors.Is(e,context.Canceled){result.State="canceled";result.Error="execution context canceled"}
	}
	if err=publish(dir,"result.json",result);err!=nil{return Task{},fmt.Errorf("execution claimed; result publication failed: %w",err)}
	return s.Get(id)
}

// List is bounded; pagination by lexical ID is stable for an unchanged store.
func (s Store) List(after string)([]Task,error){
	out:=make([]Task,0)
	if after!=""&&!validID(after){return nil,errors.New("invalid cursor")}
	f,err:=os.Open(filepath.Join(s.Dir,"tasks"))
	if errors.Is(err,os.ErrNotExist){return out,nil}
	if err!=nil{return nil,err}
	defer f.Close()
	entries,err:=f.ReadDir(maxScan+1)
	if err!=nil&&!errors.Is(err,io.EOF){return nil,err}
	if len(entries)>maxScan{return nil,errors.New("task directory scan limit exceeded")}
	ids:=make([]string,0)
	for _,e:=range entries{
		if e.IsDir()&&validID(e.Name())&&e.Name()>after{ids=append(ids,e.Name())}
	}
	sort.Strings(ids)
	for _,id:=range ids{
		t,e:=s.Get(id)
		if errors.Is(e,os.ErrNotExist){continue} // directory prepared before request publication
		if e!=nil{return nil,e}
		out=append(out,t)
		if len(out)==maxList{break}
	}
	return out,nil
}
