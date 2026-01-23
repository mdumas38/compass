package threads

import "time"

// seedThreadData holds thread definition + plan scaffold
type seedThreadData struct {
	thread    *Thread
	planDesc  string
	planSteps []string
}

// canonicalSeedData returns the example threads created on first run.
// They describe a made-up community garden. Together they show every open
// status, each group, blockers that point at other threads, and draft plans.
func canonicalSeedData() []seedThreadData {
	now := time.Now()

	return []seedThreadData{
		// ============ GROUP-EXECUTION ============
		{
			thread: &Thread{
				ID:              "THREAD-01",
				Name:            "Example: Spring Planting Day",
				Description:     "Run the garden's yearly planting day",
				Status:          ThreadActive,
				CreatedAt:       now,
				Tags:            []string{"example", "event"},
				Intent:          "Get all twelve garden beds planted in one morning with volunteers.",
				CurrentPosition: "The date is set and the bed map is drawn. Volunteers have not been invited.",
				OpenQuestions: []string{
					"How many volunteers does each bed need?",
					"What happens if it rains?",
				},
				NextAction: "Write the volunteer invitation.",
				Blockers:   []string{},
				GroupID:    "GROUP-EXECUTION",
			},
			planDesc: "Prepare and run planting day",
			planSteps: []string{
				"Invite volunteers",
				"Assign people to beds",
				"Lay out tools and seedlings",
				"Plant and water",
			},
		},
		{
			thread: &Thread{
				ID:              "THREAD-02",
				Name:            "Example: Rain Barrel Repair",
				Description:     "Stop the leak in the north rain barrel",
				Status:          ThreadBlocked,
				CreatedAt:       now,
				Tags:            []string{"example", "repair"},
				Intent:          "Have stored rainwater ready before the dry months.",
				CurrentPosition: "The leak is at the tap. The old washer is out.",
				OpenQuestions: []string{
					"Is the tap thread worn as well?",
				},
				NextAction: "Fit the new washer and refill the barrel.",
				Blockers:   []string{"The replacement washer has not arrived"},
				GroupID:    "GROUP-EXECUTION",
			},
			planDesc: "Repair and test the barrel",
			planSteps: []string{
				"Fit the new washer",
				"Fill the barrel halfway",
				"Check for drips after a day",
			},
		},

		// ============ GROUP-PLANNING ============
		{
			thread: &Thread{
				ID:              "THREAD-03",
				Name:            "Example: Watering Rota",
				Description:     "Share summer watering between members",
				Status:          ThreadPausedWaiting,
				CreatedAt:       now,
				Tags:            []string{"example", "schedule"},
				Intent:          "Keep every bed watered without relying on one person.",
				CurrentPosition: "A weekly table is drafted with no names in it.",
				OpenQuestions: []string{
					"Are two visits a week enough in July?",
				},
				NextAction: "Fill in names once planting day is over.",
				Blockers:   []string{"Waiting for THREAD-01 to show who is taking part"},
				GroupID:    "GROUP-PLANNING",
			},
			planDesc: "Set up the rota",
			planSteps: []string{
				"Collect names",
				"Fill in the weekly table",
				"Pin it to the shed door",
			},
		},
		{
			thread: &Thread{
				ID:              "THREAD-04",
				Name:            "Example: Bed Label Redesign",
				Description:     "Make plant labels that survive the winter",
				Status:          ThreadPausedDeprioritized,
				CreatedAt:       now,
				Tags:            []string{"example", "design"},
				Intent:          "Let visitors tell what grows in each bed all year round.",
				CurrentPosition: "Slate and painted wood samples are outside for a weather test.",
				OpenQuestions: []string{
					"Which sample stays readable the longest?",
				},
				NextAction: "Photograph both samples and compare them.",
				Blockers:   []string{"Set aside until THREAD-01 is closed"},
				GroupID:    "GROUP-PLANNING",
			},
			planDesc: "Choose a label material",
			planSteps: []string{
				"Compare the samples",
				"Pick one material",
				"Label one bed as a trial",
			},
		},

		// ============ GROUP-IDEAS ============
		{
			thread: &Thread{
				ID:              "THREAD-05",
				Name:            "Example: Beehive Corner",
				Description:     "Consider keeping bees at the far end of the garden",
				Status:          ThreadParkedLongTerm,
				CreatedAt:       now,
				Tags:            []string{"example", "idea"},
				Intent:          "Find out whether bees would suit the garden and its neighbours.",
				CurrentPosition: "The idea is written down. Nobody has looked into it.",
				OpenQuestions: []string{
					"How far from the path must a hive stand?",
					"Who would look after it?",
				},
				NextAction: "Ask a beekeeping club for a visit.",
				Blockers:   []string{"Not before next year"},
				GroupID:    "GROUP-IDEAS",
			},
			planDesc: "Find out if it is feasible",
			planSteps: []string{
				"Talk to a beekeeping club",
				"Ask the neighbours",
				"Decide yes or no",
			},
		},
		{
			thread: &Thread{
				ID:              "THREAD-06",
				Name:            "Example: Compost Comparison",
				Description:     "Test two compost mixes side by side",
				Status:          ThreadActive,
				CreatedAt:       now,
				Tags:            []string{"example", "experiment"},
				Intent:          "Learn which compost mix gives stronger bean plants.",
				CurrentPosition: "Two trays are sown, one for each mix.",
				OpenQuestions: []string{
					"Is plant height a fair measure?",
				},
				NextAction: "Measure the seedlings in both trays.",
				Blockers:   []string{},
				GroupID:    "GROUP-IDEAS",
			},
			planDesc: "Run a four-week comparison",
			planSteps: []string{
				"Measure both trays weekly",
				"Write down the results",
				"Choose a mix for THREAD-01",
			},
		},
	}
}
