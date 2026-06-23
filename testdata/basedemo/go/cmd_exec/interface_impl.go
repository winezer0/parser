package cmd_exec

import (
	"github.com/winezer0/parser/testdata/basedemo/go/common"
)

type InterfaceImpl struct {
	common.VulnChild
}

func (i InterfaceImpl) Run(cmd string) string {
	return i.Exec(cmd)
}
