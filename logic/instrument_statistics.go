package logic

import (
	"cmp"
	"iter"
	"slices"
	"time"
)

func NewStatisticsInstrument(g *Grid) *StatisticsInstrument {
	step := g.StepCount.Load()
	return &StatisticsInstrument{
		grid: g,
		step: step,
		stats: []StepStatistic{
			{
				Step:       step,
				Timestamp:  time.Now().UnixNano(),
				Population: g.Population(),
			},
		},
	}
}

type StatisticsInstrument struct {
	grid  *Grid
	stats []StepStatistic
	step  uint64
}

type StepStatistic struct {
	Step       uint64
	Timestamp  int64 // Unix nanoseconds
	Population int
	Births     int
	Deaths     int
	Changes    int
}

var _ StepInstrumentation = (*StatisticsInstrument)(nil)
var _ StepStopInstrumentation = (*StatisticsInstrument)(nil)
var _ DualUseInstrumentation = (*StatisticsInstrument)(nil)

func (s *StatisticsInstrument) InstrumentStop(step uint64, locations []int) bool {
	s.Instrument(step, locations)
	return false
}

func (s *StatisticsInstrument) Instrument(step uint64, locations []int) {
	if step == s.step+1 {
		s.step = step
		prev := s.stats[len(s.stats)-1]
		this := StepStatistic{
			Step:       step,
			Timestamp:  time.Now().UnixNano(),
			Population: prev.Population,
			Changes:    len(locations),
		}
		for _, idx := range locations {
			if s.grid.cells[idx] == aliveCell {
				this.Births++
				this.Population++
			} else {
				this.Deaths++
				this.Population--
			}
		}
		s.stats = append(s.stats, this)
	}
}

func (s *StatisticsInstrument) StepsCount() int {
	s.grid.mutex.Lock()
	result := len(s.stats)
	s.grid.mutex.Unlock()
	return result
}

func (s *StatisticsInstrument) Step() int {
	s.grid.mutex.Lock()
	result := s.step
	s.grid.mutex.Unlock()
	return int(result)
}

func (s *StatisticsInstrument) Latest() (result StepStatistic) {
	s.grid.mutex.Lock()
	if len(s.stats) > 0 {
		result = s.stats[len(s.stats)-1]
	}
	s.grid.mutex.Unlock()
	return result
}

func (s *StatisticsInstrument) First(n int) (result []StepStatistic) {
	s.grid.mutex.Lock()
	defer s.grid.mutex.Unlock()
	if n > 0 {
		n = min(n, len(s.stats))
		result = slices.Clone(s.stats[:n])
	}
	return result
}

func (s *StatisticsInstrument) Last(n int) (result []StepStatistic) {
	s.grid.mutex.Lock()
	defer s.grid.mutex.Unlock()
	if n > 0 {
		n = min(n, len(s.stats))
		result = slices.Clone(s.stats[len(s.stats)-n:])
	}
	return result
}

func (s *StatisticsInstrument) Since(step int, max int) (result []StepStatistic) {
	s.grid.mutex.Lock()
	defer s.grid.mutex.Unlock()
	idx, found := slices.BinarySearchFunc(s.stats, uint64(step), func(a StepStatistic, b uint64) int {
		return cmp.Compare(a.Step, b)
	})
	if found {
		idx++
	}
	result = slices.Clone(s.stats[idx:])
	if max > 0 {
		max = min(max, len(result))
		result = result[len(result)-max:]
	}
	return result
}

func (s *StatisticsInstrument) Stats() []StepStatistic {
	s.grid.mutex.Lock()
	result := slices.Clone(s.stats)
	s.grid.mutex.Unlock()
	return result
}

func (s *StatisticsInstrument) StatsIter() iter.Seq[StepStatistic] {
	s.grid.mutex.Lock()
	result := slices.Clone(s.stats)
	s.grid.mutex.Unlock()
	return func(yield func(StepStatistic) bool) {
		for _, v := range result {
			if !yield(v) {
				return
			}
		}
	}
}
