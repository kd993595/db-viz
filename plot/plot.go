package plot

import (
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
)

type CoordSystem int

const (
	Cartesian CoordSystem = iota + 1
	Polar
)

var columnRegex = regexp.MustCompile(`^([a-zA-Z0-9_]+)\.([a-zA-Z0-9_]+)$`)

type Aesthetic struct {
	X       string
	Y       string
	Size    string
	Color   string
	Shape   string
	Filter  *filter
	columns map[string]struct{}
	table   string
}

type DBplot struct {
	graph       string
	connection  *sql.DB
	logger      *slog.Logger
	width       int
	height      int
	marginLeft  int
	marginRight int
	marginTop   int
	marginDown  int
	coords      CoordSystem
	//data mapping
	aes        Aesthetic
	extraCols  []string
	dataScaler map[string]Scaler
	//geometries
	geoms []Geometry
}

func NewPlot(conn *sql.DB, logger *slog.Logger) DBplot {
	plot := DBplot{}
	plot.connection = conn
	plot.marginLeft = 50
	plot.marginRight = 50
	plot.marginDown = 50
	plot.marginTop = 50
	plot.geoms = make([]Geometry, 0)
	plot.extraCols = make([]string, 0)
	plot.logger = logger

	return plot
}

func (d *DBplot) Aes(aes Aesthetic) *DBplot {
	aes.columns = make(map[string]struct{})
	if aes.X != "" {
		matches := columnRegex.FindStringSubmatch(aes.X)
		if len(matches) != 3 {
			panic("x aes not in correct format, should be 'column.tablename'")
		}
		colStr := matches[1]
		tableStr := matches[2]
		aes.X = colStr
		aes.columns[colStr] = struct{}{}
		aes.table = tableStr
	}
	if aes.Y != "" {
		matches := columnRegex.FindStringSubmatch(aes.Y)
		if len(matches) != 3 {
			panic("y aes not in correct format, should be 'column.tablename'")
		}
		colStr := matches[1]
		tableStr := matches[2]
		aes.Y = colStr
		aes.columns[colStr] = struct{}{}
		aes.table = tableStr
	}

	if aes.Size != "" {
		matches := columnRegex.FindStringSubmatch(aes.Size)
		if len(matches) != 3 {
			panic("size aes not in correct format, should be 'column.tablename'")
		}
		colStr := matches[1]
		tableStr := matches[2]
		aes.Size = colStr
		aes.columns[colStr] = struct{}{}
		aes.table = tableStr
	}

	if aes.Color != "" {
		matches := columnRegex.FindStringSubmatch(aes.Color)
		if len(matches) != 3 {
			panic("color aes not in correct format, should be 'column.tablename'")
		}
		colStr := matches[1]
		tableStr := matches[2]
		aes.Color = colStr
		aes.columns[colStr] = struct{}{}
		aes.table = tableStr
	}

	if aes.Shape != "" {
		matches := columnRegex.FindStringSubmatch(aes.Shape)
		if len(matches) != 3 {
			panic("shape aes not in correct format, should be 'column.tablename'")
		}
		colStr := matches[1]
		tableStr := matches[2]
		aes.Shape = colStr
		aes.columns[colStr] = struct{}{}
		aes.table = tableStr
	}

	d.aes = aes
	return d
}

func (d *DBplot) AddGeometry(geom Geometry) {
	var x_set, y_set, size_set, fill_set, color_set, shape_set bool
	if d.aes.X != "" {
		x_set = true
	}
	if d.aes.Y != "" {
		y_set = true
	}
	if d.aes.Size != "" {
		size_set = true
	}
	if d.aes.Color != "" {
		fill_set = true
		color_set = true
	}
	if d.aes.Shape != "" {
		shape_set = true
	}
	_ = x_set
	_ = y_set

	switch g := geom.(type) {
	case *GeomPoint:
		if !size_set {
			g.SetSize(5)
		}
		if !fill_set {
			g.SetFill("#222")
		}
		if !color_set {
			g.SetColor("#222")
		}
		if !shape_set {
			g.SetShape(CIRCLE)
		}
	case *GeomPiePoint:
	default:
		panic("not a valid geometry type passed in")
	}

	cols := geom.Columns()
	if len(cols) > 0 {
		for i := range cols {
			if _, ok := d.aes.columns[cols[i]]; !ok {
				d.aes.columns[cols[i]] = struct{}{}
				d.extraCols = append(d.extraCols, cols[i])
			}
		}
	}
	d.geoms = append(d.geoms, geom)
}

func (d DBplot) Render(w, h int) (string, error) {
	d.width = w
	d.height = h
	var sb strings.Builder

	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 -1000 1000 1000" fill="none">`, d.width, d.height)
	sb.WriteString(svg)

	// draw axes
	sb.WriteString("<g>")
	xaxis := fmt.Sprintf("<line x1=\"%d\" y1=\"-%d\" x2=\"%d\" y2=\"-%d\" stroke=\"black\"/>", d.marginLeft, d.marginDown, 1000-d.marginRight, d.marginDown)
	sb.WriteString(xaxis)
	yaxis := fmt.Sprintf("<line x1=\"%d\" y1=\"-%d\" x2=\"%d\" y2=\"-%d\" stroke=\"black\"/>", d.marginLeft, d.marginDown, d.marginLeft, 1000-d.marginTop)
	sb.WriteString(yaxis)
	sb.WriteString("</g>")

	// render geometries (by this point all scalars defined for each variable)
	var sqldata strings.Builder
	sqldata.WriteString("SELECT ")
	if d.aes.X != "" {
		sqldata.WriteString(d.aes.X)
		sqldata.WriteByte(',')
	} else {
		sqldata.WriteString("0,")
	}

	if d.aes.Y != "" {
		sqldata.WriteString(d.aes.Y)
		sqldata.WriteByte(',')
	} else {
		sqldata.WriteString("0,")
	}

	if d.aes.Size != "" {
		sqldata.WriteString(d.aes.Size)
		sqldata.WriteByte(',')
	} else {
		sqldata.WriteString("0,")
	}

	if d.aes.Color != "" {
		sqldata.WriteString(d.aes.Color)
		sqldata.WriteByte(',')
	} else {
		sqldata.WriteString("0,")
	}

	if d.aes.Shape != "" {
		sqldata.WriteString(d.aes.Shape)
	} else {
		sqldata.WriteByte('0')
	}

	if len(d.extraCols) == 0 {
		sqldata.WriteByte(' ')
	} else {
		for i := range d.extraCols {
			sqldata.WriteByte(',')
			sqldata.WriteString(d.extraCols[i])
		}
		sqldata.WriteByte(' ')
	}

	sqldata.WriteString("FROM ")
	sqldata.WriteString(d.aes.table)
	if d.aes.Filter == nil || d.aes.Filter.conditionals.Len() == 0 {
		sqldata.WriteByte(';')
	} else {
		sqldata.WriteString(" WHERE ")
		sqldata.WriteString(d.aes.Filter.conditionals.String())
		sqldata.WriteByte(';')
	}

	if d.logger != nil {
		d.logger.Info(sqldata.String())
	}

	values := make([]any, 5+len(d.extraCols)) //x,y,size,color,shape, extracols...
	valuePtr := make([]any, 5+len(d.extraCols))
	valmap := make(map[string]any, 5+len(d.extraCols))
	for i := range valuePtr {
		valuePtr[i] = &values[i]
	}
	for i := range d.geoms {
		d.geoms[i].prepare(d.connection)
	}
	rows, err := d.connection.Query(sqldata.String())
	if err != nil {
		return "", err
	}

	for rows.Next() {
		err := rows.Scan(valuePtr...)
		if err != nil {
			return "", err
		}
		valmap["x"] = values[0]
		valmap["y"] = values[1]
		valmap["size"] = values[2]
		valmap["color"] = values[3]
		valmap["shape"] = values[4]
		for i := range d.extraCols {
			valmap[d.extraCols[i]] = values[5+i]
		}

		for i := range d.geoms {
			d.geoms[i].calculate(valmap)
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}

	allbounds := make(map[string]*Boundary, 5+len(d.extraCols))
	allbounds["x"] = new(Boundary)
	allbounds["x"].strs = make(map[string]int)
	allbounds["y"] = new(Boundary)
	allbounds["y"].strs = make(map[string]int)
	allbounds["size"] = new(Boundary)
	allbounds["size"].strs = make(map[string]int)
	allbounds["color"] = new(Boundary)
	allbounds["color"].strs = make(map[string]int)
	allbounds["shape"] = new(Boundary)
	allbounds["shape"].strs = make(map[string]int)
	for i := range d.extraCols {
		allbounds[d.extraCols[i]] = new(Boundary)
		allbounds[d.extraCols[i]].strs = make(map[string]int)
	}

	for i := range d.geoms {
		geombounds := d.geoms[i].bounds()
		allbounds["x"].merge(geombounds["x"])
		allbounds["y"].merge(geombounds["y"])
		allbounds["size"].merge(geombounds["size"])
		allbounds["color"].merge(geombounds["color"])
		allbounds["shape"].merge(geombounds["shape"])
		for j := range d.extraCols {
			allbounds[d.extraCols[j]].merge(geombounds[d.extraCols[j]])
		}
	}

	d.dataScaler = make(map[string]Scaler)
	for k, v := range allbounds {
		if v.typebound == 1 {
			scale := NewScalerLinear(v.fmin, v.fmax, float64(d.marginLeft), float64(1000-d.marginRight))
			d.dataScaler[k] = &scale
		} else if v.typebound == 2 {
			scale := NewScalerBand(v.strs, float64(d.marginLeft), float64(1000-d.marginRight), 20, 10)
			d.dataScaler[k] = &scale
		} else if v.typebound == 3 {
			scale := NewColorScalar(v.strs)
			d.dataScaler[k] = &scale
		}
	}

	for i := range d.geoms {
		sb.WriteString("<g>")

		for tmpstr := d.geoms[i].render(d.dataScaler); tmpstr != ""; tmpstr = d.geoms[i].render(d.dataScaler) {
			sb.WriteString(tmpstr)
		}

		sb.WriteString("</g>")
	}

	sb.WriteString("<g>")
	if d.dataScaler["x"] != nil {
		ticks := d.dataScaler["x"].Ticks(5)
		for i := range ticks {
			tline := fmt.Sprintf("<line x1=\"%.2f\" y1=\"-%d\" x2=\"%.2f\" y2=\"-%d\" stroke=\"black\"/>", ticks[i], d.marginDown, ticks[i], d.marginDown-10)
			sb.WriteString(tline)
		}
		tickStr, err := d.dataScaler["x"].TickVals()
		if err != nil {
			return "", err
		}
		for i := range tickStr {
			ttext := fmt.Sprintf("<text text-anchor=\"middle\" x=\"%.2f\" y=\"-%d\" fill=\"black\" font-size=\".75em\">%s</text>", ticks[i], d.marginDown-20, tickStr[i])
			sb.WriteString(ttext)
		}
	}
	if d.dataScaler["y"] != nil {
		ticks := d.dataScaler["y"].Ticks(5)
		for i := range ticks {
			tline := fmt.Sprintf("<line x1=\"%d\" y1=\"-%.2f\" x2=\"%d\" y2=\"-%.2f\" stroke=\"black\"/>", d.marginLeft, ticks[i], d.marginLeft-10, ticks[i])
			sb.WriteString(tline)
		}
		tickStr, err := d.dataScaler["y"].TickVals()
		if err != nil {
			return "", err
		}
		for i := range tickStr {
			ttext := fmt.Sprintf("<text text-anchor=\"end\" x=\"%d\" y=\"-%.2f\" fill=\"black\" font-size=\".75em\">%s</text>", d.marginLeft-10, ticks[i]-4, tickStr[i])
			sb.WriteString(ttext)
		}
	}
	sb.WriteString("</g>")

	sb.WriteString("</svg>")
	return sb.String(), nil
}

func toFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int8:
		return float64(x), true
	case int16:
		return float64(x), true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint:
		return float64(x), true
	case uint8:
		return float64(x), true
	case uint16:
		return float64(x), true
	case uint32:
		return float64(x), true
	case uint64:
		return float64(x), true
	case float32:
		return float64(x), true
	case float64:
		return x, true
	default:
		return 0, false
	}
}
