package ultrasonic

import (
	"fmt"
	"math"

	"github.com/mjibson/go-dsp/fft"
)

// Signal represents an acoustic signal with samples and sampling rate
type Signal struct {
	Samples       []float64 // Array of real samples
	SampleRate_Hz float64   // Sample rate in Hz
}

// NewSignal creates a new Signal with the given samples and sample rate
func NewSignal(samples []float64, sampleRate_Hz float64) Signal {
	return Signal{
		Samples:       samples,
		SampleRate_Hz: sampleRate_Hz,
	}
}

// Chirp generates a linear frequency sweep signal from 38kHz to 42kHz over 250µs
func Chirp() Signal {
	// Constants for the chirp signal
	startFreq_Hz := 38000.0   // 38 kHz
	endFreq_Hz := 42000.0     // 42 kHz
	duration_S := 250e-6      // 250 microseconds
	sampleRate_Hz := 100000.0 // 100 kHz

	// Calculate number of samples needed
	numSamples := int(duration_S * sampleRate_Hz)
	samples := make([]float64, numSamples)

	// Calculate frequency sweep rate (Hz/s)
	sweepRate_HzpS := (endFreq_Hz - startFreq_Hz) / duration_S

	// Generate chirp samples
	for i := 0; i < numSamples; i++ {
		t_S := float64(i) / sampleRate_Hz
		// Instantaneous frequency = startFreq + sweepRate*t
		// Phase = integral of 2*pi*f(t) dt = 2*pi*(startFreq*t + 0.5*sweepRate*t^2)
		phase_rad := 2.0 * math.Pi * (startFreq_Hz*t_S + 0.5*sweepRate_HzpS*t_S*t_S)
		samples[i] = math.Sin(phase_rad)
	}

	return NewSignal(samples, sampleRate_Hz)
}

// Echo simulates the echo of a signal from source to target to sink
func (s Signal) Echo(source, target, sink Point) Signal {
	toTarget := s.Direct(source, target)
	toSink := toTarget.Direct(target, sink)

	return toSink
}

// Combine adds another signal to this signal, sample by sample.
// Both signals are assumed to start at the same time.
// If signals have different lengths, the shorter one is effectively padded with zeros.
// If signals have different sample rates, an error is returned.
func (s Signal) Combine(other Signal) (Signal, error) {
	// Verify both signals have the same sample rate
	if s.SampleRate_Hz != other.SampleRate_Hz {
		return Signal{}, fmt.Errorf("cannot combine signals with different sample rates (%.1f Hz vs %.1f Hz)",
			s.SampleRate_Hz, other.SampleRate_Hz)
	}

	// Find the length of the longer signal
	maxLen := len(s.Samples)
	if len(other.Samples) > maxLen {
		maxLen = len(other.Samples)
	}

	// Create new samples array for combined signal
	combined := make([]float64, maxLen)

	// Add samples from both signals
	for i := 0; i < maxLen; i++ {
		// Add sample from first signal if within its length
		if i < len(s.Samples) {
			combined[i] = s.Samples[i]
		}
		// Add sample from second signal if within its length
		if i < len(other.Samples) {
			combined[i] += other.Samples[i]
		}
	}

	return NewSignal(combined, s.SampleRate_Hz), nil
}

// Direct simulates direct path propagation of a signal between source and sink
func (s Signal) Direct(source, sink Point) Signal {
	// Calculate direct path distance
	distance_M := source.DistanceTo(sink)

	// Calculate time delay for the direct path
	delay_S := distance_M / SpeedOfSound_MpS

	// Calculate number of delay samples needed
	delaySamples := int(delay_S * s.SampleRate_Hz)

	// Create new signal with delay + original signal length
	totalSamples := delaySamples + len(s.Samples)
	samples := make([]float64, totalSamples)

	// Calculate attenuation factor using inverse square law
	// Sound intensity decreases with square of distance
	attenuation := 1.0 / (distance_M * distance_M)

	// Copy the attenuated input signal after the delay
	for i := 0; i < len(s.Samples); i++ {
		if delaySamples+i < len(samples) {
			samples[delaySamples+i] = s.Samples[i] * attenuation
		}
	}

	return NewSignal(samples, s.SampleRate_Hz)
}

// hilbertTransform performs a Hilbert transform on a signal using FFT
// It shifts each frequency component by 90 degrees in the frequency domain
func hilbertTransform(samples []float64) []float64 {
	// Compute the FFT of the input signal
	X := fft.FFTReal(samples)
	n := len(X)

	// For a Hilbert transform:
	// 1. Zero out the negative frequencies
	// 2. Double the positive frequencies (except DC and Nyquist)
	// 3. Shift phase by -90 degrees (multiply by -j) for positive frequencies
	for k := 0; k < n; k++ {
		if k == 0 || k == n/2 { // DC and Nyquist components
			X[k] = 0
		} else if k < n/2 { // Positive frequencies
			X[k] = complex(0, -2) * X[k] // -j * 2
		} else { // Negative frequencies
			X[k] = 0
		}
	}

	// Compute the inverse FFT and take the real part
	hilbert := fft.IFFT(X)
	result := make([]float64, n)
	for i := 0; i < n; i++ {
		result[i] = real(hilbert[i])
	}

	return result
}

// Reverse returns a new signal with the samples in reverse order
func (s Signal) Reverse() Signal {
	reversed := make([]float64, len(s.Samples))
	for i := 0; i < len(s.Samples); i++ {
		reversed[i] = s.Samples[len(s.Samples)-1-i]
	}
	return NewSignal(reversed, s.SampleRate_Hz)
}

// CrossCorrelate computes the complex cross-correlation between two signals
// Returns two signals: magnitude and phase (in radians) of the correlation at each lag
// The sample rate of the outputs matches the inputs
func (s Signal) CrossCorrelate(other Signal) (magnitude Signal, phase Signal, err error) {
	if s.SampleRate_Hz != other.SampleRate_Hz {
		return Signal{}, Signal{}, fmt.Errorf("cannot correlate signals with different sample rates (%.1f Hz vs %.1f Hz)",
			s.SampleRate_Hz, other.SampleRate_Hz)
	}

	// Get the quadrature component using Hilbert transform
	otherQuad := hilbertTransform(other.Samples)

	// The correlation length will be len(s) + len(other) - 1
	corrLen := len(s.Samples) + len(other.Samples) - 1
	corrMag := make([]float64, corrLen)
	corrPhase := make([]float64, corrLen)

	// For each possible lag
	for lag := 0; lag < corrLen; lag++ {
		sumReal, sumImag := 0.0, 0.0
		// For each overlapping sample
		for i := 0; i < len(s.Samples); i++ {
			otherIdx := i - (lag - len(other.Samples) + 1)
			if otherIdx >= 0 && otherIdx < len(other.Samples) {
				// Real part is the standard correlation
				sumReal += s.Samples[i] * other.Samples[otherIdx]
				// Imaginary part uses the Hilbert transform
				sumImag += s.Samples[i] * otherQuad[otherIdx]
			}
		}
		// Convert real and imaginary components to magnitude and phase
		corrMag[lag] = math.Sqrt(sumReal*sumReal + sumImag*sumImag)
		corrPhase[lag] = math.Atan2(sumImag, sumReal)
	}

	return NewSignal(corrMag, s.SampleRate_Hz),
		NewSignal(corrPhase, s.SampleRate_Hz),
		nil
}
