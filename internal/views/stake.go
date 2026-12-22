package views

import "github.com/stevetosak/skiwatch/internal/report"

// A snow stake is the banded pole that stands in the snow at a resort. Its
// drawing is stakeHeight units high and has a band for each tenth of it.
const (
	stakeHeight = 100
	stakeBands  = 10
)

// stakeScale is the depth in centimetres at the top of every stake on the
// page: one metre, or as many metres as the deepest snow needs. One scale for
// all makes the resorts comparable.
func stakeScale(r report.Report) int {
	const metre = 100
	scale := metre
	for _, resort := range r.Resorts {
		for _, cm := range []*int{resort.SnowCM.Base, resort.SnowCM.Upper} {
			for cm != nil && *cm > scale {
				scale += metre
			}
		}
	}
	return scale
}

// snowOnStake is how high the snow stands in the drawing.
func snowOnStake(cm, scale int) int {
	return cm * stakeHeight / scale
}
