package identity

import (
	"os"
	"path/filepath"
	"testing"
)
func TestEnsure(t *testing.T) {
	dir:=t.TempDir()
	a,err:=Ensure(dir,"cell")
	if err!=nil {t.Fatal(err)}
	b,err:=Ensure(dir,"new-name")
	if err!=nil || b.ID!=a.ID || b.Name!=a.Name {t.Fatal(b,err)}
	if err=os.WriteFile(filepath.Join(dir,filename),[]byte("corrupt"),0600);err!=nil {t.Fatal(err)}
	if _,err=Ensure(dir,"cell");err==nil {t.Fatal("corrupt identity replaced")}
}
