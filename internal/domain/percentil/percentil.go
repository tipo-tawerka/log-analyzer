// Package percentil предоставляет функции для вычисления перцентиля.
package percentil

import (
	"sort"
)

// Percentile накапливает числовые данные для вычисления перцентилей.
type Percentile struct {
	data []float64
}

// NewPercentile создает новый экземпляр структуры для вычисления перцентилей.
func NewPercentile() *Percentile {
	return &Percentile{}
}

// Add добавляет новое значение в набор данных для расчета перцентилей.
func (p *Percentile) Add(value float64) {
	p.data = append(p.data, value)
}

// GetPercentile вычисляет заданный перцентиль от накопленных данных.
func (p *Percentile) GetPercentile(percentile float64) float64 {
	if len(p.data) == 0 {
		return 0
	}
	sort.Float64s(p.data)
	index := (percentile / 100) * float64(len(p.data)-1)
	lower := int(index)
	upper := lower + 1
	if upper >= len(p.data) {
		return p.data[lower]
	}
	weight := index - float64(lower)
	return p.data[lower]*(1-weight) + p.data[upper]*weight
}
