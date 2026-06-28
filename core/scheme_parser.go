package core

import "strings"

// Action describes one step in the render queue.
type Action struct {
	Frame       int
	Type        string // "render" or "copy"
	SourceFrame int
}

// ParseScheme converts a scheme string and frame range into a list of Actions.
func ParseScheme(scheme string, startFrame, endFrame int) []Action {
	schemePatterns := map[string][]int{
		`"1"`:           {0},
		`"1.5" 0,`:      {0, 1},
		`"1.5" 0→1,`:    {1, 0},
		`"2"`:           {1},
		`"2.5" 0→1→2,`:  {2, 1},
		`"2.5" 0→1,`:    {1, 2},
		`"3"`:           {2},
		`"3.5" 0→1→2→3,`: {3, 2},
		`"3.5" 0→1→2,`:  {2, 3},
		`"4"`:           {3},
	}

	pattern := []int{0}
	for key, val := range schemePatterns {
		if strings.HasPrefix(scheme, key) {
			pattern = val
			break
		}
	}

	var queue []Action
	currentFrame := startFrame
	patternIdx := 0

	for currentFrame <= endFrame {
		copies := pattern[patternIdx%len(pattern)]
		queue = append(queue, Action{Frame: currentFrame, Type: "render", SourceFrame: currentFrame})

		for c := 1; c <= copies; c++ {
			queue = append(queue, Action{Frame: currentFrame + c, Type: "copy", SourceFrame: currentFrame})
		}

		currentFrame += (1 + copies)
		patternIdx++
	}

	return queue
}
