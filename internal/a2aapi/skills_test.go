package a2aapi

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSecureSkillPermissions(t *testing.T){
	a,ac,as:=securePeer(t,"alpha")
	b,bc,bs:=securePeer(t,"beta")
	if err:=as.Allow(b.ID);err!=nil{t.Fatal(err)}
	if err:=bs.Allow(a.ID);err!=nil{t.Fatal(err)}
	l,err:=net.Listen("tcp4","127.0.0.1:0")
	if err!=nil{t.Fatal(err)}
	defer l.Close()
	ctx,cancel:=context.WithCancel(context.Background())
	done:=make(chan error,1)
	go func(){done<-ServeSecure(ctx,l,a.Name,"test",ac,as)}()
	defer func(){cancel();select{case err:=<-done:if err!=nil{t.Error(err)};case <-time.After(5*time.Second):t.Error("shutdown timeout")}}()
	url:="https://"+l.Addr().String()
	card,err:=InspectSecure(ctx,url,a.ID,bc,bs)
	if err!=nil || !hasSkill(card,"text.upper") || !hasSkill(card,"text.sha256"){t.Fatal(card,err)}
	if _,err=SendSecureSkill(ctx,url,"hello",a.ID,"text.upper",bc,bs);err==nil{t.Fatal("missing local grant")}
	if err=bs.GrantSkill(a.ID,"text.upper");err!=nil{t.Fatal(err)}
	if _,err=SendSecureSkill(ctx,url,"hello",a.ID,"text.upper",bc,bs);err==nil{t.Fatal("missing remote grant")}
	if err=as.GrantSkill(b.ID,"text.upper");err!=nil{t.Fatal(err)}
	if out,e:=SendSecureSkill(ctx,url,"hello 世界",a.ID,"text.upper",bc,bs);e!=nil||out!="HELLO 世界"{t.Fatal(out,e)}
	if err=as.RevokeSkill(b.ID,"text.upper");err!=nil{t.Fatal(err)}
	if _,err=SendSecureSkill(ctx,url,"hello",a.ID,"text.upper",bc,bs);err==nil{t.Fatal("revocation ignored")}
	if out,e:=SendSecure(ctx,url,"still echo",a.ID,bc,bs);e!=nil||out!="still echo"{t.Fatal(out,e)}
}
