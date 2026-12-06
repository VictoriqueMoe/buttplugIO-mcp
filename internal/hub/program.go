package hub

import "time"

type (
	Level struct {
		Strength float64
		Step     int32
		Exact    bool
	}

	Beat struct {
		Level Level
		For   time.Duration
	}

	Program struct {
		Start  time.Time
		Beats  []Beat
		Repeat int
		After  Level
	}
)

var Off = Level{Exact: true}

func Pulses(times int, level Level, length time.Duration) []Beat {
	var beats []Beat
	for i := range times {
		if i > 0 {
			beats = append(beats, Beat{Level: Off, For: length})
		}
		beats = append(beats, Beat{Level: level, For: length})
	}

	return beats
}

func (p Program) At(now time.Time) (Level, time.Time) {
	round := p.round()
	elapsed := max(now.Sub(p.Start), 0)
	if round == 0 || elapsed >= round*time.Duration(p.rounds()) {
		return p.After, time.Time{}
	}

	base := p.Start.Add(elapsed / round * round)
	offset := elapsed % round

	var end time.Duration
	for _, beat := range p.Beats {
		end += beat.For
		if offset < end {
			return beat.Level, base.Add(end)
		}
	}

	return p.After, time.Time{}
}

func (p Program) Done(now time.Time) bool {
	return !now.Before(p.Start.Add(p.round() * time.Duration(p.rounds())))
}

func (p Program) round() time.Duration {
	var total time.Duration
	for _, beat := range p.Beats {
		total += beat.For
	}

	return total
}

func (p Program) rounds() int {
	return max(p.Repeat, 1)
}
