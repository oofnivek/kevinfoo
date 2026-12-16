package science

// p6Paper3 is P6 Science Paper 3. Options are A to D in order.
var p6Paper3 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "Why do our hands become warm when we rub them together?",
			Options: []string{"Gravity pulls heat into them.", "Magnetic force acts between them.", "Friction between them produces heat.", "The air around them freezes."},
			answer:  "C",
			why:     "When two surfaces rub against each other, friction produces heat.",
		},
		{
			Text:    "A tennis ball flies towards a player, who hits it back over the net. What did the force from the racket do to the ball?",
			Options: []string{"Changed its direction", "Changed its material", "Took away its weight", "Stopped it from ever moving again"},
			answer:  "A",
			why:     "The ball was moving towards the player. After the hit, it moved the other way.",
		},
		{
			Text:    "The pull of gravity on the Moon is weaker than on Earth. How will an astronaut's weight on the Moon compare with the weight on Earth?",
			Options: []string{"It will be bigger on the Moon.", "It will be the same.", "It will change every minute.", "It will be smaller on the Moon."},
			answer:  "D",
			why:     "Weight depends on gravitational force. A weaker pull means a smaller weight.",
		},
		{
			Text:    "A toy clown jumps out of a box when the lid is opened. The clown is fixed to a spring that was pressed down. Why does it jump out?",
			Options: []string{"The pressed spring pushes it up.", "Gravity pushes it up.", "The lid pulls it with magnetic force.", "Friction lifts it up."},
			answer:  "A",
			why:     "A compressed spring exerts an elastic spring force as it returns to its original length.",
		},
		{
			Text:    "Why is it easy to slip on a wet, smooth floor?",
			Options: []string{"There is more friction between our shoes and the floor.", "There is less friction between our shoes and the floor.", "There is no gravity on a wet floor.", "The water makes our body lighter."},
			answer:  "B",
			why:     "The water forms a layer that reduces friction, so our shoes cannot grip well.",
		},
		{
			Text:    "Mei wants to find out how different surfaces affect how far a toy car rolls. Which of these should she change?",
			Options: []string{"The toy car", "The height of the ramp", "The type of surface", "The place on the ramp where the car starts"},
			answer:  "C",
			why:     "In a fair test, only the thing being tested is changed. She then measures how far the car rolls.",
		},
		{
			Text:    "It is easier to move a heavy box when it is placed on round wooden poles. Why?",
			Options: []string{"The poles make the box lighter.", "The poles take away gravity.", "Rolling reduces the friction under the box.", "The poles increase the friction under the box."},
			answer:  "C",
			why:     "There is less friction when the box rolls on the poles than when it slides on the ground.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "In a garden, both caterpillars and snails eat the plants. A type of bird eats both caterpillars and snails. If all the caterpillars die, what will most likely happen first?",
			Options: []string{"The birds will eat more snails.", "The birds will eat the plants.", "The snails will eat the birds.", "The plants will become consumers."},
			answer:  "A",
			why:     "The birds have lost one type of food, so they will depend more on the other.",
		},
		{
			Text:    "How does the thick stem of a cactus help it to live in a desert?",
			Options: []string{"It catches insects.", "It keeps out all light.", "It helps the cactus to move.", "It stores water."},
			answer:  "D",
			why:     "It seldom rains in a desert. The cactus uses the stored water during dry periods.",
		},
		{
			Text:    "Why are decomposers important to plants?",
			Options: []string{"They eat all the living plants.", "They give plants light.", "They stop the soil from getting wet.", "They return nutrients to the soil."},
			answer:  "D",
			why:     "Nutrients from dead matter go back into the soil, where plant roots can take them in.",
		},
		{
			Text:    "Which human activity adds a lot of carbon dioxide to the air and adds to global warming?",
			Options: []string{"Planting trees", "Burning coal and oil", "Cycling to school", "Using a cloth bag"},
			answer:  "B",
			why:     "Carbon dioxide traps heat around the Earth. Burning fuels releases a lot of it.",
		},
		{
			Text:    "Where does the energy in almost every food chain come from at the start?",
			Options: []string{"The Sun", "The soil", "The largest animal", "The decomposers"},
			answer:  "A",
			why:     "Producers use light energy from the Sun to make food. The energy then passes to the consumers.",
		},
		{
			Text:    "Twenty woodlice are placed in the middle of a box. One side is dark and the other is bright, and everything else is the same. After 10 minutes, 18 are on the dark side. What does this show?",
			Options: []string{"Most woodlice prefer the dark.", "Most woodlice prefer bright light.", "Woodlice need no water.", "Light has no effect on woodlice."},
			answer:  "A",
			why:     "The only difference was the light, and far more woodlice moved to the dark side.",
		},
		{
			Text:    "Which of these is one organism?",
			Options: []string{"All the ants in a garden", "The ants and plants in a garden", "A single ant", "The soil in a garden"},
			answer:  "C",
			why:     "An organism is one living thing. All the ants in the garden form a population.",
		},
		{
			Text:    "How do a duck's webbed feet help it?",
			Options: []string{"They let it breathe under water.", "They keep its eggs warm.", "They push more water back when it swims.", "They make it harder to see."},
			answer:  "C",
			why:     "The skin between the toes gives a larger surface to push against the water.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "Two similar plants are kept in sealed clear boxes in the light. Box X has a substance that removes carbon dioxide and box Y does not. Later, only the plant in box Y has made food. What does this show?",
			Options: []string{"Plants need soil to make food.", "Plants need carbon dioxide to make food.", "Plants do not need light to make food.", "Plants need oxygen to make food."},
			answer:  "B",
			why:     "Both plants had light and water. The only difference was the carbon dioxide.",
		},
		{
			Text:    "Before testing whether light is needed to make starch, a plant is kept in the dark for two days. Why?",
			Options: []string{"To let the leaves use up the starch they already have", "To help the leaves make more starch", "To turn the leaves into roots", "To give the plant more carbon dioxide"},
			answer:  "A",
			why:     "If no starch is left at the start, any starch found later must have been made during the test.",
		},
		{
			Text:    "A leaf has green parts and white parts. After a day in the sun, only the green parts contain starch. Why?",
			Options: []string{"Only the white parts get light.", "The white parts have too much chlorophyll.", "The green parts do not need light.", "Only the green parts have chlorophyll."},
			answer:  "D",
			why:     "Chlorophyll is needed to trap light for photosynthesis. The white parts do not have it.",
		},
		{
			Text:    "When do plants carry out respiration?",
			Options: []string{"Only in the day", "Only at night", "All the time", "Only when they have flowers"},
			answer:  "C",
			why:     "Plants need energy all the time to stay alive, so respiration never stops.",
		},
		{
			Text:    "What happens to extra sugar that a leaf makes but does not use at once?",
			Options: []string{"It changes into carbon dioxide in the soil.", "It can be changed into starch and stored.", "It changes into sunlight.", "It is always thrown out through the flowers."},
			answer:  "B",
			why:     "The plant can use the stored starch later, such as at night.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "A ball falls from a balcony. What happens to its energy as it falls?",
			Options: []string{"Potential energy changes into kinetic energy.", "Kinetic energy changes into potential energy.", "Sound energy changes into potential energy.", "Its energy does not change form."},
			answer:  "A",
			why:     "The ball gets lower and faster, so it loses potential energy and gains kinetic energy.",
		},
		{
			Text:    "Water held high behind a dam is released to turn a machine that produces electricity. Which form of energy does the water have before it is released?",
			Options: []string{"Sound energy", "Potential energy", "Light energy", "Electrical energy"},
			answer:  "B",
			why:     "The water has potential energy because it is high up. This changes into kinetic energy as the water falls.",
		},
		{
			Text:    "What energy change takes place when a candle burns?",
			Options: []string{"Light energy → potential energy and sound energy", "Electrical energy → heat energy and light energy", "Kinetic energy → potential energy", "Potential energy → heat energy and light energy"},
			answer:  "D",
			why:     "The wax stores potential energy, which is released as heat and light when it burns.",
		},
		{
			Text:    "Two identical balls are rolling. Ball P is moving faster than ball Q. Which statement is true?",
			Options: []string{"Q has more kinetic energy than P.", "Both have the same kinetic energy.", "Neither has any kinetic energy.", "P has more kinetic energy than Q."},
			answer:  "D",
			why:     "For objects of the same mass, the faster one has more kinetic energy.",
		},
		{
			Text:    "Which is the best way to save electrical energy when using an air-conditioner?",
			Options: []string{"Set it to 16°C and open the windows", "Set it to 25°C and close the doors", "Leave it on when nobody is home", "Open the doors to let the cool air out"},
			answer:  "B",
			why:     "The air-conditioner uses less energy when it does not need to cool the room as much and cool air stays in.",
		},
	}},
}
