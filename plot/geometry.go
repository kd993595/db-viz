package plot

import (
	"database/sql"
	"fmt"
	"math"
	"strings"
)

type shape_enum int

const (
	CIRCLE shape_enum = iota
	SQUARE
	TRIANGLE
)

type Geometry interface {
	Columns() []string
	prepare(*sql.DB)
	calculate(map[string]any)
	bounds() map[string]*Boundary
	render(map[string]Scaler) string
}

type GeomPoint struct {
	x          float64
	y          float64
	size       float64
	fill       string
	color      string
	shape      shape_enum
	set_x      bool
	set_y      bool
	set_size   bool
	set_fill   bool
	set_color  bool
	set_shape  bool
	allpoints  []g_point //make sure to setup before calculating points
	pointIdx   int
	boundaries map[string]*Boundary
}

type g_point struct {
	x     float64
	y     float64
	size  float64
	fill  string
	color string
	shape shape_enum
}

func (g *GeomPoint) SetX(x float64) {
	g.set_x = true
	g.x = x
}

func (g *GeomPoint) SetY(y float64) {
	g.set_y = true
	g.y = y
}

func (g *GeomPoint) SetSize(size float64) {
	g.set_size = true
	g.size = size
}

func (g *GeomPoint) SetFill(fill string) {
	g.set_fill = true
	g.fill = fill
}

func (g *GeomPoint) SetColor(color string) {
	g.set_color = true
	g.color = color
}

func (g *GeomPoint) SetShape(shape shape_enum) {
	g.set_shape = true
	g.shape = shape
}

func (g *GeomPoint) prepare(_ *sql.DB) {
	g.allpoints = make([]g_point, 0)
	g.boundaries = make(map[string]*Boundary)
	if !g.set_x {
		g.boundaries["x"] = new(Boundary)
	}
	if !g.set_y {
		g.boundaries["y"] = new(Boundary)
	}
	if !g.set_size {
		g.boundaries["size"] = new(Boundary)
	}
	if !g.set_fill {
		g.boundaries["color"] = new(Boundary)
	}
	if !g.set_color {
		g.boundaries["color"] = new(Boundary)
	}
	if !g.set_shape {
		g.boundaries["shape"] = new(Boundary)
	}
}

func (g *GeomPoint) calculate(dbvals map[string]any) {
	if g.allpoints == nil {
		panic("allpoint should not be nil by the time calculate called")
	}
	newpoint := g_point{}
	if !g.set_x {
		newpoint.x = g.boundaries["x"].calcFloat(dbvals["x"])
	} else {
		newpoint.x = g.x
	}

	if !g.set_y {
		newpoint.y = g.boundaries["y"].calcFloat(dbvals["y"])
	} else {
		newpoint.y = g.y
	}

	if !g.set_size {
		newpoint.size = g.boundaries["size"].calcFloat(dbvals["size"])
	} else {
		newpoint.size = g.size
	}

	if !g.set_fill {
		newpoint.fill = g.boundaries["color"].calcString(dbvals["color"])
	} else {
		newpoint.fill = g.fill
	}

	if !g.set_color {
		newpoint.color = g.boundaries["color"].calcString(dbvals["color"])
	} else {
		newpoint.color = g.color
	}

	if !g.set_shape {
		newpoint.shape = g.boundaries["shape"].calcShape(dbvals["shape"])
	} else {
		newpoint.shape = g.shape
	}

	g.allpoints = append(g.allpoints, newpoint)
}
func (g GeomPoint) bounds() map[string]*Boundary {
	return g.boundaries
}

func (g *GeomPoint) render(scales map[string]Scaler) string {
	if g.pointIdx >= len(g.allpoints) {
		return ""
	}
	thispoint := g.allpoints[g.pointIdx]
	g.pointIdx += 1
	var s string
	switch thispoint.shape {
	case CIRCLE:
		x, _ := scales["x"].Scale(thispoint.x)
		y, _ := scales["y"].Scale(thispoint.y)
		s = fmt.Sprintf("<circle r=\"%.2f\" cx=\"%.2f\" cy=\"-%.2f\" fill=\"%s\" stroke=\"%s\" stroke-width=\"1\"/>", thispoint.size, x, y, thispoint.fill, thispoint.color)
	}
	return s
}

func (g GeomPoint) Columns() []string {
	return nil
}

type GeomBar struct {
	x        float64
	y        float64
	size     float64
	fill     string
	color    string
	set_x    bool
	set_y    bool
	set_size bool
	set_fill bool
}

type GeomPiePoint struct {
	x          float64
	y          float64
	size       float64
	relation   tableRelation
	conn       *sql.DB
	boundaries map[string]*Boundary
	allpoints  []g_piepoint
	pointIdx   int
}
type g_piepoint struct {
	bars   []float64
	colors []int
	x      float64
	y      float64
}

func NewGeomPiePoint(color string, weight string, table tableRelation) *GeomPiePoint {
	gp := new(GeomPiePoint)
	table.colorcol = color
	table.weightcol = weight

	gp.relation = table
	return gp
}

func (gp GeomPiePoint) Columns() []string {
	alreadySet := map[string]struct{}{"x": struct{}{}, "y": struct{}{}, "size": struct{}{}, "color": struct{}{}, "shape": struct{}{}}
	cols := make([]string, 0)
	for i := range gp.relation.refparents {
		if _, ok := alreadySet[gp.relation.refparents[i]]; !ok {
			cols = append(cols, gp.relation.refparents[i])
			alreadySet[gp.relation.refparents[i]] = struct{}{}
		}
	}
	return cols
}

func (gp *GeomPiePoint) prepare(conn *sql.DB) {
	gp.conn = conn
	gp.allpoints = make([]g_piepoint, 0)
	gp.boundaries = make(map[string]*Boundary)
	gp.boundaries["color"] = new(Boundary)
	gp.boundaries["weight"] = new(Boundary)
	gp.boundaries["x"] = new(Boundary)
	gp.boundaries["y"] = new(Boundary)
}

func (gp *GeomPiePoint) calculate(rowinput map[string]any) {
	var subtable strings.Builder
	subtable.WriteString("SELECT ")
	subtable.WriteString(gp.relation.colorcol)
	subtable.WriteByte(',')
	subtable.WriteString(gp.relation.weightcol)
	subtable.WriteString(" FROM ")
	subtable.WriteString(gp.relation.table)
	if len(gp.relation.refconds) > 0 {
		subtable.WriteString(" WHERE ")
		for i := range gp.relation.refconds {
			subtable.WriteString(gp.relation.refconds[i])
			queryparam := rowinput[gp.relation.refparents[i]]
			switch x := queryparam.(type) {
			case int, int8, int16, int32, int64:
				subtable.WriteString(fmt.Sprintf("%d", x))
			case uint, uint8, uint16, uint32, uint64:
				subtable.WriteString(fmt.Sprintf("%d", x))
			case float32, float64:
				subtable.WriteString(fmt.Sprintf("%f", x))
			case string:
				subtable.WriteString(fmt.Sprintf("'%s'", x))
			default:
				panic("unknown type in subquery for scatterpie calculate")
			}
			if i != len(gp.relation.refconds)-1 {
				subtable.WriteString(" AND ")
			} else {
				subtable.WriteByte(' ')
			}
		}
	}

	if gp.relation.grouping != "" {
		subtable.WriteString("GROUP BY ")
		subtable.WriteString(gp.relation.grouping)
	}
	subtable.WriteByte(';')
	fmt.Println(subtable.String())

	values := make([]any, 2)
	newpoint := g_piepoint{}
	newpoint.bars = make([]float64, 0)
	newpoint.colors = make([]int, 0)
	x := gp.boundaries["x"].calcFloat(rowinput["x"])
	y := gp.boundaries["y"].calcFloat(rowinput["y"])
	newpoint.x = x
	newpoint.y = y
	rows, err := gp.conn.Query(subtable.String())
	if err != nil {
		panic("error getting rows for geompiepoint")
	}
	for rows.Next() {
		err := rows.Scan(&values[0], &values[1])
		if err != nil {
			panic("error scanning rows in geompiepoint")
		}
		cx := gp.boundaries["color"].calcStrInt(values[0])
		wx := gp.boundaries["weight"].calcSumFloat(values[1])
		newpoint.bars = append(newpoint.bars, wx)
		newpoint.colors = append(newpoint.colors, cx)
	}
	if err := rows.Err(); err != nil {
		panic("error in rows in geompiepoint")
	}
	gp.allpoints = append(gp.allpoints, newpoint)
}

func (gp *GeomPiePoint) bounds() map[string]*Boundary {
	return gp.boundaries
}

func (gp *GeomPiePoint) render(scales map[string]Scaler) string {
	if gp.pointIdx >= len(gp.allpoints) {
		return ""
	}
	thispoint := gp.allpoints[gp.pointIdx]
	gp.pointIdx += 1
	var s strings.Builder
	s.WriteString("<svg viewbox=\"-1 -1 2 2\" width=\"50\" height=\"50\" transform=")
	x, _ := scales["x"].Scale(thispoint.x)
	y, _ := scales["y"].Scale(thispoint.y)
	s.WriteString(fmt.Sprintf("\"translate(%.2f, -%.2f) rotate(-90)\">", x, y))
	var cumsum float64
	var prevperc float64
	for i := range thispoint.bars {
		cumsum += thispoint.bars[i]
	}

	if len(thispoint.bars) == 1 {
		s.WriteString("<circle r=\"1\" cx=\"0\" cy=\"0\" fill=\"")
		s.WriteString(scales["color"].(*ColorScaler).ScaleColor(thispoint.colors[0]))
		s.WriteString("\"/>")
	}

	for i := range thispoint.bars {
		cx := math.Cos(2 * math.Pi * prevperc)
		cy := math.Sin(2 * math.Pi * prevperc)
		barprec := thispoint.bars[i] / cumsum
		prevperc += barprec
		cx2 := math.Cos(2 * math.Pi * prevperc)
		cy2 := math.Sin(2 * math.Pi * prevperc)
		largearc := 0
		if barprec > .5 {
			largearc = 1
		}
		s.WriteString("<path d=\"")
		s.WriteString(fmt.Sprintf("M %.3f %.3f A 1 1 0 %d 1 %.3f %.3f L 0 0\"", cx, cy, largearc, cx2, cy2))
		s.WriteString(" fill=\"")
		barcolor := scales["color"].(*ColorScaler).ScaleColor(thispoint.colors[i])
		s.WriteString(barcolor)
		s.WriteString("\"></path>")
	}
	s.WriteString("</svg>")
	fmt.Println(s.String(), "")
	return s.String()
}

/*<svg viewBox="-1 -1 2 2"
  width="100" height="100"
  transform="translate(100,-100) rotate(-90)">

  <path d="M 1 0 A 1 1 0 0 1 .8 .59 L 0 0" fill="green"></path>
  <path d="M .8 .59 A 1 1 0 0 1 -.5 .9 L 0 0" fill="green"></path>
  </svg>*/

type tableRelation struct {
	table      string
	colorcol   string
	weightcol  string
	grouping   string
	refconds   []string
	refparents []string
}

func Relation(t string) tableRelation {
	tr := tableRelation{}
	tr.table = t
	return tr
}

func (t tableRelation) Where(f *filter) tableRelation {
	t.refconds = f.refconds
	t.refparents = f.refparents
	return t
}

func (t tableRelation) GroupBy(col string) tableRelation {
	t.grouping = col
	return t
}
