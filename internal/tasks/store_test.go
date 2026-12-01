package tasks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)
const owner="sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const id="0123456789abcdef0123456789abcdef"
func submit(t *testing.T,s Store)Task{
	t.Helper()
	v,e:=s.Submit(id,"text.upper","hello 世界",time.Second)
	if e!=nil{t.Fatal(e)}
	return v
}
func TestLifecycleAndIdempotency(t *testing.T){
	s:=Store{Dir:t.TempDir(),Owner:owner}
	a:=submit(t,s)
	b:=submit(t,s)
	if a.State!="submitted"||a.Request.Created!=b.Request.Created{t.Fatal(a,b)}
	if _,e:=s.Submit(id,"echo","different",time.Second);!errors.Is(e,ErrConflict){t.Fatal(e)}
	r,e:=s.Run(context.Background(),id)
	if e!=nil||r.State!="completed"||r.Result.Output!="HELLO 世界"{t.Fatal(r,e)}
	if _,e=s.Run(context.Background(),id);!errors.Is(e,ErrClaimed){t.Fatal(e)}
	reopened:=Store{Dir:s.Dir,Owner:owner}
	got,e:=reopened.Get(id)
	if e!=nil||got.State!="completed"||got.Result.Output!=r.Result.Output{t.Fatal(got,e)}
	if _,e=(Store{Dir:s.Dir,Owner:"sha256:"+strings.Repeat("b",64)}).Get(id);e==nil{t.Fatal("owner bypass")}
	list,e:=s.List("")
	if e!=nil||len(list)!=1{t.Fatal(list,e)}
	if list,e=s.List(id);e!=nil||len(list)!=0{t.Fatal(list,e)}
}
func TestConcurrentClaim(t *testing.T){
	s:=Store{Dir:t.TempDir(),Owner:owner}
	submit(t,s)
	var count atomic.Int32
	var wg sync.WaitGroup
	for i:=0;i<24;i++{
		wg.Add(1)
		go func(){
			defer wg.Done()
			_,e:=s.run(context.Background(),id,func(context.Context,string,string)(string,error){count.Add(1);return "done",nil})
			if e!=nil&&!errors.Is(e,ErrClaimed){t.Error(e)}
		}()
	}
	wg.Wait()
	if count.Load()!=1{t.Fatal("execution count",count.Load())}
}
func TestCancelAndInterrupted(t *testing.T){
	s:=Store{Dir:t.TempDir(),Owner:owner}
	submit(t,s)
	r,e:=s.Cancel(id)
	if e!=nil||r.State!="canceled"{t.Fatal(r,e)}
	if _,e=s.Run(context.Background(),id);!errors.Is(e,ErrClaimed){t.Fatal(e)}
	s=Store{Dir:t.TempDir(),Owner:owner}
	submit(t,s)
	dir,_:=s.path(id)
	if e=publish(dir,"claim.json",Claim{Action:"run",At:time.Now().UTC()});e!=nil{t.Fatal(e)}
	r,e=s.Get(id)
	if e!=nil||r.State!="running_or_interrupted"{t.Fatal(r,e)}
	if _,e=s.Run(context.Background(),id);!errors.Is(e,ErrClaimed){t.Fatal("interrupted task replayed",e)}
	if _,e=s.Cancel(id);!errors.Is(e,ErrClaimed){t.Fatal(e)}
}
func TestCancelRace(t *testing.T){
	s:=Store{Dir:t.TempDir(),Owner:owner}
	submit(t,s)
	var count atomic.Int32
	var wg sync.WaitGroup
	wg.Add(2)
	go func(){defer wg.Done();_,e:=s.Cancel(id);if e!=nil&&!errors.Is(e,ErrClaimed){t.Error(e)}}()
	go func(){defer wg.Done();_,e:=s.run(context.Background(),id,func(context.Context,string,string)(string,error){count.Add(1);return "done",nil});if e!=nil&&!errors.Is(e,ErrClaimed){t.Error(e)}}()
	wg.Wait()
	r,e:=s.Get(id)
	if e!=nil{t.Fatal(e)}
	if (r.State=="canceled"&&count.Load()==0)||(r.State=="completed"&&count.Load()==1){return}
	t.Fatal(r,count.Load())
}
func TestTimeoutAndCorruption(t *testing.T){
	s:=Store{Dir:t.TempDir(),Owner:owner}
	if _,e:=s.Submit(id,"echo","test",time.Millisecond);e!=nil{t.Fatal(e)}
	r,e:=s.run(context.Background(),id,func(ctx context.Context,_,_ string)(string,error){<-ctx.Done();return "",ctx.Err()})
	if e!=nil||r.State!="timed_out"{t.Fatal(r,e)}
	if _,e=s.Get("../escape");e==nil{t.Fatal("path traversal")}
	dir,_:=s.path(id)
	if e=os.WriteFile(filepath.Join(dir,"request.json"),[]byte("{broken"),0600);e!=nil{t.Fatal(e)}
	if _,e=s.Run(context.Background(),id);e==nil{t.Fatal("corrupt task executed")}
}
