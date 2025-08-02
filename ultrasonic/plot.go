package ultrasonic

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
)

// plotlyTemplate is the HTML template for creating an interactive plot using Plotly.js
const plotlyTemplate = `
<!DOCTYPE html>
<html>
<head>
    <script src="https://cdn.plot.ly/plotly-2.24.1.min.js"></script>
</head>
<body>
    <div id="plot"></div>
    <script>
        var trace = {
            x: [{{range $i, $x := .TimePoints}}{{if $i}}, {{end}}{{$x}}{{end}}],
            y: [{{range $i, $y := .Samples}}{{if $i}}, {{end}}{{$y}}{{end}}],
            type: 'scatter',
            mode: 'lines',
            name: '{{.Title}}'
        };

        {{if .SecondaryY}}
        var trace2 = {
            x: [{{range $i, $x := .TimePoints}}{{if $i}}, {{end}}{{$x}}{{end}}],
            y: [{{range $i, $y := .SecondarySamples}}{{if $i}}, {{end}}{{$y}}{{end}}],
            type: 'scatter',
            mode: 'lines',
            name: '{{.SecondaryTitle}}',
            yaxis: 'y2'
        };
        {{end}}

        var layout = {
            title: '{{.Title}}',
            xaxis: {
                title: 'Time (S)',
                showgrid: true,
                zeroline: true
            },
            yaxis: {
                title: '{{.YAxisTitle}}',
                showgrid: true,
                zeroline: true
            },
            {{if .SecondaryY}}
            yaxis2: {
                title: '{{.SecondaryYAxisTitle}}',
                overlaying: 'y',
                side: 'right',
                showgrid: false,
                zeroline: false
            },
            {{end}}
            showlegend: true,
            hovermode: 'closest'
        };

        var data = [trace{{if .SecondaryY}}, trace2{{end}}];
        Plotly.newPlot('plot', data, layout);
    </script>
</body>
</html>
`

type plotData struct {
	TimePoints          []float64
	Samples             []float64
	SecondarySamples    []float64
	Title               string
	SecondaryTitle      string
	YAxisTitle          string
	SecondaryYAxisTitle string
	SecondaryY          bool
}

// PlotOptions contains optional parameters for plotting
type PlotOptions struct {
	Title      string // Title of the plot
	OutputPath string // Path where the HTML file will be saved
}

// DefaultPlotOptions returns the default plotting options
func DefaultPlotOptions() PlotOptions {
	return PlotOptions{
		Title:      "Signal Plot",
		OutputPath: "signal_plot.html",
	}
}

// Plot creates an interactive plot of the signal with default options
func (s Signal) Plot() error {
	return PlotSignalInteractive(s, DefaultPlotOptions())
}

// PlotSignalInteractive creates an interactive HTML plot of the signal with time in seconds
// on the x-axis and saves it to the specified file path
func PlotSignalInteractive(signal Signal, opts PlotOptions) error {
	// Use default options if not specified
	if opts.Title == "" {
		opts.Title = DefaultPlotOptions().Title
	}
	if opts.OutputPath == "" {
		opts.OutputPath = DefaultPlotOptions().OutputPath
	}

	// Create time points array
	timePoints := make([]float64, len(signal.Samples))
	for i := range signal.Samples {
		timePoints[i] = float64(i) / signal.SampleRate_Hz
	}

	// Prepare data for the template
	data := plotData{
		TimePoints: timePoints,
		Samples:    signal.Samples,
		Title:      opts.Title,
	}

	// Parse the template
	tmpl, err := template.New("plot").Parse(plotlyTemplate)
	if err != nil {
		return fmt.Errorf("error parsing template: %v", err)
	}

	// Execute the template with our data
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("error executing template: %v", err)
	}

	// Write to file
	if err := os.WriteFile(opts.OutputPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("error writing to file: %v", err)
	}

	return nil
}

// PlotMagnitudeAndPhase creates an interactive plot showing both magnitude and phase
// of a correlation or similar analysis, with magnitude on the left y-axis and phase
// on the right y-axis
func PlotMagnitudeAndPhase(magnitude Signal, phase Signal, opts PlotOptions) error {
	if len(magnitude.Samples) != len(phase.Samples) ||
		magnitude.SampleRate_Hz != phase.SampleRate_Hz {
		return fmt.Errorf("magnitude and phase signals must have same length and sample rate")
	}

	// Use default options if not specified
	if opts.Title == "" {
		opts.Title = "Magnitude and Phase Plot"
	}
	if opts.OutputPath == "" {
		opts.OutputPath = DefaultPlotOptions().OutputPath
	}

	// Create time points array
	timePoints := make([]float64, len(magnitude.Samples))
	for i := range magnitude.Samples {
		timePoints[i] = float64(i) / magnitude.SampleRate_Hz
	}

	// Prepare data for the template
	data := plotData{
		TimePoints:          timePoints,
		Samples:             magnitude.Samples,
		SecondarySamples:    phase.Samples,
		Title:               opts.Title,
		SecondaryTitle:      "Phase",
		YAxisTitle:          "Magnitude",
		SecondaryYAxisTitle: "Phase (radians)",
		SecondaryY:          true,
	}

	// Parse the template
	tmpl, err := template.New("plot").Parse(plotlyTemplate)
	if err != nil {
		return fmt.Errorf("error parsing template: %v", err)
	}

	// Execute the template with our data
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("error executing template: %v", err)
	}

	// Write to file
	if err := os.WriteFile(opts.OutputPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("error writing to file: %v", err)
	}

	return nil
}
