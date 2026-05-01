package plot

import (
	"fmt"
	"math"
)

type Boundary struct {
	typebound int //1=number,2=string, otherwise unknown and check
	fmin      float64
	fmax      float64
	strs      map[string]int
	numstr    int
}

func (b *Boundary) merge(otherb *Boundary) {
	if otherb == nil {
		return
	}
	if otherb.typebound == 1 {
		if b.typebound == 0 {
			b.fmin = otherb.fmin
			b.fmax = otherb.fmax
		} else {
			if otherb.fmin < b.fmin {
				b.fmin = otherb.fmin
			}
			if otherb.fmax > b.fmax {
				b.fmax = otherb.fmax
			}
		}
		b.typebound = 1
	} else if otherb.typebound == 2 {
		for k := range otherb.strs {
			if _, ok := b.strs[k]; !ok {
				b.strs[k] = b.numstr
				b.numstr += 1
			}
		}
		b.typebound = 2
	} else if otherb.typebound == 3 {
		for k := range otherb.strs {
			if _, ok := b.strs[k]; !ok {
				b.strs[k] = b.numstr
				b.numstr += 1
			}
		}
		b.typebound = 3
	}
}

func (b *Boundary) calcFloat(val any) float64 {
	if b.typebound == 0 {
		f, ok := toFloat64(val)
		if ok {
			b.typebound = 1
			b.fmin = f
			b.fmax = f
			return f
		}

		s, ok := val.(string)
		if ok {
			if b.strs == nil {
				b.strs = make(map[string]int)
			}
			if _, present := b.strs[s]; !present {
				b.strs[s] = b.numstr
				b.numstr += 1
			}
			return float64(b.strs[s])
		}
		panic("should not reach here, db val not number or string")
	} else if b.typebound == 1 {
		f, _ := toFloat64(val)
		if f < b.fmin {
			b.fmin = f
		} else if f > b.fmax {
			b.fmax = f
		}
		return f
	} else if b.typebound == 2 {
		s := val.(string)
		if _, present := b.strs[s]; !present {
			b.strs[s] = b.numstr
			b.numstr += 1
		}
		return float64(b.strs[s])
	} else {
		panic("should not reach here typebound set outside possible values for boundary")
	}
}

func (b *Boundary) calcSumFloat(val any) float64 {
	if b.typebound == 0 {
		f, ok := toFloat64(val)
		if ok {
			b.typebound = 1
			b.fmin = 0
			b.fmax = f
			return f
		}

		s, ok := val.(string)
		if ok {
			if b.strs == nil {
				b.strs = make(map[string]int)
			}
			if _, present := b.strs[s]; !present {
				b.strs[s] = b.numstr
				b.numstr += 1
			}
			return float64(b.strs[s])
		}
		panic("should not reach here, db val not number or string")
	} else if b.typebound == 1 {
		f, _ := toFloat64(val)
		b.fmax += f
		return f
	} else if b.typebound == 2 {
		s := val.(string)
		if _, present := b.strs[s]; !present {
			b.strs[s] = b.numstr
			b.numstr += 1
		}
		return float64(b.strs[s])
	} else {
		panic("should not reach here typebound set outside possible values for boundary")
	}
}

func (b *Boundary) calcString(val any) string {
	if b.typebound == 0 {
		s, ok := val.(string)
		if !ok {
			panic("db val should be string for calcString")
		}
		if b.strs == nil {
			b.strs = make(map[string]int)
		}
		if _, present := b.strs[s]; !present {
			b.strs[s] = b.numstr
			b.numstr += 1
		}
		return s
	} else if b.typebound == 2 {
		s := val.(string)
		if _, present := b.strs[s]; !present {
			b.strs[s] = b.numstr
			b.numstr += 1
		}
		return s
	} else {
		panic("calc string expect string from database")
	}
}

func (b *Boundary) calcStrInt(val any) int {
	if b.typebound == 0 {
		s, ok := val.(string)
		if !ok {
			panic("db val should be string for calcString")
		}
		if b.strs == nil {
			b.strs = make(map[string]int)
		}
		if _, present := b.strs[s]; !present {
			b.strs[s] = b.numstr
			b.numstr += 1
		}
		b.typebound = 3
		return b.strs[s]
	} else if b.typebound == 3 {
		s := val.(string)
		if _, present := b.strs[s]; !present {
			b.strs[s] = b.numstr
			b.numstr += 1
		}
		return b.strs[s]
	} else {
		panic("calc string expect string from database")
	}
}

func (b *Boundary) calcShape(val any) shape_enum {
	return CIRCLE
}

type ScaleType int

const (
	LINEAR ScaleType = iota
	BAND
	COLOR
)

type Scaler interface {
	Scale(x any) (float64, error)
	Ticks(count int) []float64
	TickVals() ([]string, error)
	Type() ScaleType
}

type LinearScaler struct {
	domainMin  float64
	domainMax  float64
	niceDomMin float64
	niceDomMax float64
	rangeMin   float64
	rangeMax   float64
	tickvals   []string
}

func NewScalerLinear(dMin, dMax, rMin, rMax float64) LinearScaler {
	ls := LinearScaler{}

	ls.domainMin = dMin
	ls.domainMax = dMax
	ls.rangeMin = rMin
	ls.rangeMax = rMax

	span := dMax - dMin
	step := math.Pow(10, math.Floor(math.Log10(span/2))) //interval can be 1,2,5,10
	ls.niceDomMin = math.Floor(dMin/step) * step
	ls.niceDomMax = math.Ceil(dMax/step) * step

	// fmt.Printf("dom1: %f, dom2: %f, ndom1: %f, ndom2: %f, range1: %f, range2: %f\n", ls.domainMin, ls.domainMax, ls.niceDomMin, ls.niceDomMax, ls.rangeMin, ls.rangeMax)

	return ls
}

// input must be of type float64 otherwise error returned
func (l LinearScaler) Scale(xa any) (float64, error) {
	x, ok := toFloat64(xa)
	if !ok {
		return 0, ErrDomainWrongType
	}
	if x < l.niceDomMin || x > l.niceDomMax {
		return 0, ErrDomainOutOfBound
	}
	t := (x - l.niceDomMin) / (l.niceDomMax - l.niceDomMin)
	scaled := l.rangeMin + t*(l.rangeMax-l.rangeMin)
	return scaled, nil
}
func (l LinearScaler) UnsafeScale(x float64) float64 {
	t := (x - l.niceDomMin) / (l.niceDomMax - l.niceDomMin)
	scaled := l.rangeMin + t*(l.rangeMax-l.rangeMin)
	return scaled
}

func (l *LinearScaler) Ticks(count int) []float64 {
	ticks := make([]float64, 0, count)

	span := l.niceDomMax - l.niceDomMin
	stepRaw := span / float64(count)
	power := math.Floor(math.Log10(stepRaw))
	magnitude := math.Pow(10, power)

	residual := stepRaw / magnitude
	var niceStep float64
	if residual < 1.5 {
		niceStep = 1 * magnitude
	} else if residual < 3 {
		niceStep = 2 * magnitude
	} else if residual < 7 {
		niceStep = 5 * magnitude
	} else {
		niceStep = 10 * magnitude
	}

	first := math.Ceil(l.niceDomMin/niceStep) * niceStep
	last := math.Floor(l.niceDomMax/niceStep) * niceStep

	l.tickvals = make([]string, 0, count)
	for t := first; t <= last; t += niceStep {
		ticks = append(ticks, l.UnsafeScale(t))
		l.tickvals = append(l.tickvals, fmt.Sprintf("%.6g", t))
	}

	return ticks
}

func (l LinearScaler) TickVals() ([]string, error) {
	if l.tickvals == nil {
		return nil, ErrTicksNotSet
	}
	return l.tickvals, nil
}
func (l LinearScaler) Type() ScaleType {
	return LINEAR
}

type BandScaler struct {
	domain    map[string]int
	tickvals  []string
	padOuter  float64
	padInner  float64
	bandWidth float64
	rangeMin  float64
	rangeMax  float64
}

func NewScalerBand(domain map[string]int, rMin, rMax, padOut, padIn float64) BandScaler {
	bs := BandScaler{}

	bs.tickvals = make([]string, len(domain))
	for k, v := range domain {
		bs.tickvals[v] = k
	}
	bs.domain = domain
	bs.rangeMin = rMin
	bs.rangeMax = rMax
	bs.padInner = padIn
	bs.padOuter = padOut

	numBands := len(bs.domain)
	span := bs.rangeMax - bs.rangeMin
	span -= bs.padOuter * 2
	span -= bs.padInner * float64(numBands-1)
	bs.bandWidth = span / float64(numBands)

	return bs
}

// must be of type string for input
func (b BandScaler) Scale(x any) (float64, error) {
	xstr, ok := x.(string)
	if !ok {
		return 0, ErrDomainWrongType
	}
	idx, ok := b.domain[xstr]
	if !ok {
		return 0, ErrDomainOutOfBound
	}
	output := b.padOuter
	step := b.bandWidth + b.padInner
	output += step * float64(idx-1)
	output += b.bandWidth / 2

	return output, nil
}

func (b BandScaler) Ticks(count int) []float64 {
	ticks := make([]float64, 0, count)

	step := b.bandWidth + b.padInner
	t := b.padOuter + b.bandWidth/2
	for range len(b.domain) {
		ticks = append(ticks, t)
		t += step
	}

	return ticks
}

func (b BandScaler) TickVals() ([]string, error) {
	return b.tickvals, nil
}

func (b BandScaler) Type() ScaleType {
	return BAND
}

type ColorScaler struct {
	colors [10]string
	domain []string
}

func NewColorScalar(domain map[string]int) ColorScaler {
	cs := ColorScaler{}
	cs.colors = [10]string{"#1f77b4", "#ff7f0e", "#2ca02c", "#d62728", "#9467bd", "#8c564b", "#e377c2", "#7f7f7f", "#bcbd22", "#17becf"}
	cs.domain = make([]string, len(domain))
	for k, v := range domain {
		cs.domain[v] = k
	}
	return cs
}

func (c *ColorScaler) ScaleColor(x int) string {
	return c.colors[x%10]
}

func (c *ColorScaler) Scale(x any) (float64, error) {
	return 0, nil
}

func (c *ColorScaler) Ticks(count int) []float64 {
	return nil
}

func (c *ColorScaler) TickVals() ([]string, error) {
	return c.domain, nil
}

func (c ColorScaler) Type() ScaleType {
	return COLOR
}
