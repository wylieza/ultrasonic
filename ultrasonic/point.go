package ultrasonic

import "math"

// Point represents a position in polar coordinates with range in meters and angle in radians
type Point struct {
	Range float64 // Range in meters
	Angle float64 // Angle in radians
}

// NewPoint creates a new Point with the given range and angle
func NewPoint(r float64, angle float64) Point {
	return Point{
		Range: r,
		Angle: angle,
	}
}

// DistanceTo calculates the distance to another point using law of cosines
func (p Point) DistanceTo(other Point) float64 {
	return math.Sqrt(
		p.Range*p.Range +
			other.Range*other.Range -
			2*p.Range*other.Range*math.Cos(other.Angle-p.Angle),
	)
}
