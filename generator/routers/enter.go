package routers

import (
	"inuang/core"
	"inuang/generator/routers/gen"
)

var InitRouters = []*core.GroupBase{
	// gen
	gen.GenGroup,
}
