package main

import (
	"fmt"
	"log"
	"math"

	"github.com/wylieza/ultrasonic/ultrasonic"
)

func main() {
	// Set up the geometry
	source := ultrasonic.NewPoint(0, 0)   // Source at origin
	target := ultrasonic.NewPoint(1.0, 0) // Target at 1m directly ahead

	// Create 8 sinks symmetrically spaced 85mm apart
	spacing_M := 0.085 // 85mm spacing
	sinks := make([]ultrasonic.Point, 8)
	for i := 0; i < 4; i++ {
		// Left side sinks (negative angles)
		sinks[i] = ultrasonic.NewPoint(spacing_M*(float64(i)+1), -math.Pi/2)
		// Right side sinks (positive angles)
		sinks[7-i] = ultrasonic.NewPoint(spacing_M*(float64(i)+1), math.Pi/2)
	}

	// Generate chirp signal
	chirp := ultrasonic.Chirp()

	// Initialize an empty signal with the same sample rate as our chirp
	combined := ultrasonic.NewSignal([]float64{}, chirp.SampleRate_Hz)

	// Process each sink
	for _, sink := range sinks {
		// Get direct path signal
		direct := chirp.Direct(source, sink)

		// Get echo signal
		echo := chirp.Echo(source, target, sink)

		// Combine direct and echo for this sink
		sinkTotal, err := direct.Combine(echo)
		if err != nil {
			log.Fatalf("Error combining direct and echo signals: %v", err)
		}

		// Add this sink's total to the combined signal
		combined, err = combined.Combine(sinkTotal)
		if err != nil {
			log.Fatalf("Error combining signals: %v", err)
		}
	}

	// Plot the combined signal
	if err := combined.Plot(); err != nil {
		log.Fatalf("Error plotting signals: %v", err)
	}

	// Create time-reversed chirp for cross-correlation
	refChirp := chirp.Reverse()
	
	// Cross-correlate the combined signal with the reversed reference chirp
	mag, phase, err := combined.CrossCorrelate(refChirp)
	if err != nil {
		log.Fatalf("Error cross correlating signals: %v", err)
	}
	if err := ultrasonic.PlotMagnitudeAndPhase(mag, phase, ultrasonic.PlotOptions{
		Title:      "Cross-Correlation Analysis",
		OutputPath: "correlation_analysis.html",
	}); err != nil {
		log.Fatalf("Error plotting signals: %v", err)
	}

	// Print geometry information
	fmt.Printf("Source at (%.3fm, %.1f°)\n", source.Range, source.Angle*180/math.Pi)
	fmt.Printf("Target at (%.3fm, %.1f°)\n", target.Range, target.Angle*180/math.Pi)
	fmt.Println("\nSink positions:")
	for i, sink := range sinks {
		fmt.Printf("Sink %d at (%.3fm, %.1f°)\n", i+1, sink.Range, sink.Angle*180/math.Pi)
	}
	fmt.Println("Plot saved to chirp_and_echo.html")
	fmt.Println("Open the file in a web browser to view the interactive plot")
}
