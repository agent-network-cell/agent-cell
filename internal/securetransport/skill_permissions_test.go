package securetransport

import "testing"

func TestSkillGrantIsolation(t *testing.T){
	id,_,s:=makePeer(t)
	if s.GrantSkill(id,"text.upper")==nil{t.Fatal("grant to unpaired")}
	allow(t,s,id)
	if s.AllowedSkill(id,"text.upper") || !s.AllowedSkill(id,"echo"){t.Fatal("implicit grant")}
	if err:=s.GrantSkill(id,"text.upper");err!=nil{t.Fatal(err)}
	if !s.AllowedSkill(id,"text.upper") || s.AllowedSkill(id,"text.sha256"){t.Fatal("wrong grant")}
	if err:=s.RevokeSkill(id,"text.upper");err!=nil{t.Fatal(err)}
	if s.AllowedSkill(id,"text.upper") || !s.AllowedSkill(id,"echo"){t.Fatal("wrong revocation")}
	if err:=s.GrantSkill(id,"text.sha256");err!=nil{t.Fatal(err)}
	if err:=s.Revoke(id);err!=nil{t.Fatal(err)}
	allow(t,s,id)
	if s.AllowedSkill(id,"text.sha256"){t.Fatal("grant resurrected")}
	if s.GrantSkill(id,"../echo")==nil{t.Fatal("invalid grant")}
}
