package plot

import (
	"fmt"
	"strings"
)

type refParent string

func Parent(column string) refParent {
	return refParent(column)
}
func ParentX() refParent {
	return refParent("x")
}
func ParentY() refParent {
	return refParent("y")
}

type filter struct {
	conditionals strings.Builder
	refconds     []string
	refparents   []string
}

func NewFilter() *filter {
	f := filter{}
	f.refconds = make([]string, 0)
	f.refparents = make([]string, 0)
	return &f
}

func (f *filter) NotEQ(col string, val any) *filter {
	var cond string

	switch x := val.(type) {
	case int8, int16, int32, int64, int, uint, uint8, uint16, uint32, uint64:
		cond = fmt.Sprintf("%s != %d", col, x)
	case float32, float64:
		cond = fmt.Sprintf("%s != %f", col, x)
	case string:
		cond = fmt.Sprintf("%s != %s", col, x)
	default:
		panic(fmt.Sprintf("type not supported (%T)", val))
	}

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond)
	} else {
		f.conditionals.WriteString(cond)
	}
	return f
}

func (f *filter) EQ(col string, val any) *filter {
	var cond string

	switch x := val.(type) {
	case int8, int16, int32, int64, int, uint, uint8, uint16, uint32, uint64:
		cond = fmt.Sprintf("%s = %d", col, x)
	case float32, float64:
		cond = fmt.Sprintf("%s = %f", col, x)
	case string:
		cond = fmt.Sprintf("%s = %s", col, x)
	case refParent:
		f.refconds = append(f.refconds, fmt.Sprintf("%s = ", col))
		f.refparents = append(f.refparents, string(x))
		return f
	default:
		panic(fmt.Sprintf("type not supported (%T)", val))
	}

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond)
	} else {
		f.conditionals.WriteString(cond)
	}
	return f
}

func (f *filter) LEQ(col string, val any) *filter {
	var cond string

	switch x := val.(type) {
	case int8, int16, int32, int64, int, uint, uint8, uint16, uint32, uint64:
		cond = fmt.Sprintf("%s <= %d", col, x)
	case float32, float64:
		cond = fmt.Sprintf("%s <= %f", col, x)
	case string:
		cond = fmt.Sprintf("%s <= %s", col, x)
	default:
		panic(fmt.Sprintf("type not supported (%T)", val))
	}

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond)
	} else {
		f.conditionals.WriteString(cond)
	}
	return f
}

func (f *filter) LT(col string, val any) *filter {
	var cond string

	switch x := val.(type) {
	case int8, int16, int32, int64, int, uint, uint8, uint16, uint32, uint64:
		cond = fmt.Sprintf("%s < %d", col, x)
	case float32, float64:
		cond = fmt.Sprintf("%s < %f", col, x)
	case string:
		cond = fmt.Sprintf("%s < %s", col, x)
	default:
		panic(fmt.Sprintf("type not supported (%T)", val))
	}

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond)
	} else {
		f.conditionals.WriteString(cond)
	}
	return f
}

func (f *filter) GEQ(col string, val any) *filter {
	var cond string

	switch x := val.(type) {
	case int8, int16, int32, int64, int, uint, uint8, uint16, uint32, uint64:
		cond = fmt.Sprintf("%s >= %d", col, x)
	case float32, float64:
		cond = fmt.Sprintf("%s >= %f", col, x)
	case string:
		cond = fmt.Sprintf("%s >= %s", col, x)
	default:
		panic(fmt.Sprintf("type not supported (%T)", val))
	}

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond)
	} else {
		f.conditionals.WriteString(cond)
	}
	return f
}

func (f *filter) GT(col string, val any) *filter {
	var cond string

	switch x := val.(type) {
	case int8, int16, int32, int64, int, uint, uint8, uint16, uint32, uint64:
		cond = fmt.Sprintf("%s > %d", col, x)
	case float32, float64:
		cond = fmt.Sprintf("%s > %f", col, x)
	case string:
		cond = fmt.Sprintf("%s > %s", col, x)
	default:
		panic(fmt.Sprintf("type not supported (%T)", val))
	}

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond)
	} else {
		f.conditionals.WriteString(cond)
	}
	return f
}

func (f *filter) IN(col string, vals []string) *filter {
	var cond strings.Builder

	cond.WriteString(col)
	cond.WriteString(" IN (")

	for i := 0; i < len(vals)-1; i++ {
		cond.WriteString(fmt.Sprintf("'%s',", vals[i]))
	}
	cond.WriteByte('\'')
	cond.WriteString(vals[len(vals)-1])
	cond.WriteByte('\'')
	cond.WriteByte(')')

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond.String())
	} else {
		f.conditionals.WriteString(cond.String())
	}
	return f
}

func (f *filter) NotIN(col string, vals []string) *filter {
	var cond strings.Builder

	cond.WriteString(col)
	cond.WriteString(" NOT IN (")

	for i := 0; i < len(vals)-1; i++ {
		cond.WriteString(fmt.Sprintf("'%s',", vals[i]))
	}
	cond.WriteByte('\'')
	cond.WriteString(vals[len(vals)-1])
	cond.WriteByte('\'')
	cond.WriteByte(')')

	if f.conditionals.Len() != 0 {
		f.conditionals.WriteString(" AND ")
		f.conditionals.WriteString(cond.String())
	} else {
		f.conditionals.WriteString(cond.String())
	}
	return f
}

func Count(s string) string {
	return fmt.Sprintf("count(%s)", s)
}
