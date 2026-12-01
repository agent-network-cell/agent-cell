package securetransport

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/agent-network-cell/agent-cell/internal/skills"
)

// Extra skills are separate from the legacy Echo pairing permission.
func (s Store) skillPath(id,skill string)(string,error) {
	if !ValidID(id) || !skills.Valid(skill) || skill=="echo" {
		return "",errors.New("invalid peer or extra skill")
	}
	return filepath.Join(s.Dir,"trust",id[7:]+".skill-"+skill),nil
}

func (s Store) AllowedSkill(id,skill string) bool {
	if !s.Allowed(id) {return false}
	if skill=="echo" {return true}
	p,err:=s.skillPath(id,skill)
	if err!=nil{return false}
	f,err:=os.Open(p)
	if err!=nil{return false}
	defer f.Close()
	st,err:=f.Stat()
	if err!=nil || !st.Mode().IsRegular() || st.Size()!=int64(len(skill)+1){return false}
	b,err:=io.ReadAll(io.LimitReader(f,int64(len(skill)+2)))
	return err==nil && string(b)==skill+"\n"
}

func (s Store) GrantSkill(id,skill string) error {
	if !s.Allowed(id){return errors.New("pair with peer before granting a skill")}
	p,err:=s.skillPath(id,skill)
	if err!=nil{return err}
	f,err:=os.OpenFile(p,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
	if errors.Is(err,os.ErrExist) {
		if s.AllowedSkill(id,skill){return nil}
		return errors.New("invalid existing skill grant")
	}
	if err!=nil{return err}
	_,err=io.WriteString(f,skill+"\n")
	if err==nil{err=f.Sync()}
	if e:=f.Close();err==nil{err=e}
	if err!=nil{_ = os.Remove(p)}
	return err
}

func (s Store) RevokeSkill(id,skill string)error{
	p,err:=s.skillPath(id,skill)
	if err!=nil{return err}
	err=os.Remove(p)
	if errors.Is(err,os.ErrNotExist){return nil}
	return err
}
