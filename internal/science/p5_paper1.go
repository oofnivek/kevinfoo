package science

// p5Paper1 is P5 Science Paper 1. Options are A to D in order.
var p5Paper1 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "What is the basic unit of life?",
			Options: []string{"Blood", "Seed", "Air", "Cell"},
			answer:  "D",
			why:     "All living things are made of one or more cells.",
		},
		{
			Text:    "Which of these can be passed from parents to their child?",
			Options: []string{"A scar from a fall", "The shape of the ears", "A new haircut", "The ability to speak French"},
			answer:  "B",
			why:     "Many body features are passed on from parents. Scars, haircuts and learned skills are not.",
		},
		{
			Text:    "What happens during pollination of a flower?",
			Options: []string{"Pollen lands on the stigma.", "Seeds are scattered by the wind.", "A seed starts to grow.", "The fruit becomes ripe."},
			answer:  "A",
			why:     "Pollination is the transfer of pollen from an anther to a stigma.",
		},
		{
			Text:    "What happens during fertilisation in humans?",
			Options: []string{"An egg is made in the ovary.", "A baby is born.", "A sperm is made in the testis.", "A sperm fuses with an egg."},
			answer:  "D",
			why:     "The male reproductive cell (sperm) joins with the female reproductive cell (egg).",
		},
		{
			Text:    "Where in the mother's body does a fertilised egg develop into a baby?",
			Options: []string{"Stomach", "Ovary", "Womb", "Lungs"},
			answer:  "C",
			why:     "The fertilised egg grows and develops in the womb until the baby is born.",
		},
		{
			Text:    "What is the correct order of these processes in a flowering plant?",
			Options: []string{"Fertilisation, pollination, germination, seed dispersal", "Seed dispersal, pollination, fertilisation, germination", "Pollination, fertilisation, seed dispersal, germination", "Pollination, seed dispersal, fertilisation, germination"},
			answer:  "C",
			why:     "Pollen must reach the stigma before fertilisation can happen. Seeds then form, are scattered and grow.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "At what temperature does pure ice melt?",
			Options: []string{"0°C", "10°C", "37°C", "100°C"},
			answer:  "A",
			why:     "Ice changes into water at 0°C, which is called its melting point.",
		},
		{
			Text:    "A puddle on a path disappears after some hours of sunshine. No water soaks into the ground. What happened to the water?",
			Options: []string{"It condensed and became ice.", "It melted and became steam.", "It evaporated and became water vapour in the air.", "It froze and became water vapour."},
			answer:  "C",
			why:     "The water gained heat and changed from a liquid to a gas.",
		},
		{
			Text:    "Water droplets form on the outside of a cold can of drink. Where do they come from?",
			Options: []string{"The drink inside the can", "The metal of the can", "Ice inside the can", "Water vapour in the air around the can"},
			answer:  "D",
			why:     "Water vapour touches the cold can, loses heat and condenses into droplets.",
		},
		{
			Text:    "Why do wet clothes dry faster when a fan blows on them?",
			Options: []string{"Moving air makes water evaporate faster.", "Moving air makes water condense faster.", "The fan adds water to the clothes.", "The fan freezes the water."},
			answer:  "A",
			why:     "Wind is one of the factors that speeds up evaporation.",
		},
		{
			Text:    "What is the main source of heat for the evaporation of water in the water cycle?",
			Options: []string{"The Moon", "The clouds", "The wind", "The Sun"},
			answer:  "D",
			why:     "Water in seas, rivers and lakes gains heat from the Sun and evaporates.",
		},
		{
			Text:    "Which action saves the most water while brushing your teeth?",
			Options: []string{"Leaving the tap running slowly", "Turning off the tap until you need to rinse", "Brushing for a longer time", "Using a bigger toothbrush"},
			answer:  "B",
			why:     "No water is wasted while the tap is off.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "What do the water-carrying tubes in a plant do?",
			Options: []string{"Carry food from the soil to the leaves", "Carry water from the roots to other parts of the plant", "Make food for the plant", "Take in light for the plant"},
			answer:  "B",
			why:     "Roots take in water, and these tubes carry it up the stem to the leaves and other parts.",
		},
		{
			Text:    "What do the food-carrying tubes in a plant do?",
			Options: []string{"Carry food from the leaves to other parts of the plant", "Carry water from the leaves to the soil", "Take in food from the soil", "Carry light to the roots"},
			answer:  "A",
			why:     "Leaves make food. These tubes carry it to all parts of the plant, including the roots.",
		},
		{
			Text:    "How do gases such as oxygen enter and leave a leaf?",
			Options: []string{"Through the flowers", "Through tiny openings on the leaf", "Through the food-carrying tubes in the roots", "Through the hard bark of the stem"},
			answer:  "B",
			why:     "Leaves have many tiny openings that let gases move in and out.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "Which statement about air is true?",
			Options: []string{"It is a mixture of gases.", "It is made up of oxygen only.", "It does not contain any water vapour.", "It is made up of carbon dioxide only."},
			answer:  "A",
			why:     "Air contains nitrogen, oxygen, carbon dioxide, water vapour and other gases.",
		},
		{
			Text:    "Which is the correct path of the air we breathe in?",
			Options: []string{"Nose, windpipe, lungs", "Nose, lungs, windpipe", "Windpipe, nose, lungs", "Nose, gullet, lungs"},
			answer:  "A",
			why:     "Air enters the nose, passes down the windpipe and reaches the lungs.",
		},
		{
			Text:    "What is the function of the heart?",
			Options: []string{"To take in oxygen from the air", "To pump blood around the body", "To digest food", "To make the bones strong"},
			answer:  "B",
			why:     "The heart keeps pumping so that blood flows to all parts of the body.",
		},
		{
			Text:    "Where does oxygen from the air we breathe in pass into the blood?",
			Options: []string{"Stomach", "Windpipe", "Nose", "Lungs"},
			answer:  "D",
			why:     "Oxygen passes from the air in the lungs into the blood.",
		},
		{
			Text:    "Which part does a fish use to take in oxygen from water?",
			Options: []string{"Fins", "Scales", "Gills", "Tail"},
			answer:  "C",
			why:     "Oxygen dissolved in the water passes into the blood in the gills.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "Which part of a torch circuit supplies the energy?",
			Options: []string{"Switch", "Battery", "Wire", "Bulb"},
			answer:  "B",
			why:     "The battery is the energy source in the circuit.",
		},
		{
			Text:    "What must be true before current can flow in a circuit?",
			Options: []string{"The circuit must have a gap.", "The switch must be open.", "The wires must all be the same colour.", "The circuit must be closed."},
			answer:  "D",
			why:     "Current flows only along a complete path with no gaps.",
		},
		{
			Text:    "Why is copper used to make the inside of electrical wires?",
			Options: []string{"It stops electricity from flowing.", "It makes its own electricity.", "It conducts electricity well.", "It is waterproof."},
			answer:  "C",
			why:     "Copper is a metal, and metals are good conductors of electricity.",
		},
		{
			Text:    "What does an open switch do in a circuit?",
			Options: []string{"It closes the gap, so current can flow.", "It makes a gap, so current cannot flow.", "It adds energy to the battery.", "It makes the bulb brighter."},
			answer:  "B",
			why:     "Opening a switch breaks the circuit. Closing it completes the circuit.",
		},
		{
			Text:    "Bulb X is connected to one battery. Another battery is then added in series, facing the correct way. The bulb does not blow. What happens to bulb X?",
			Options: []string{"It becomes dimmer.", "It goes out.", "It becomes brighter.", "Its brightness does not change."},
			answer:  "C",
			why:     "More batteries in series make a larger current flow through the bulb.",
		},
	}},
}
