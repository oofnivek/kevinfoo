package science

// p6Paper7 is P6 Science Paper 7. Options are A to D in order.
var p6Paper7 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "Why does a high-speed train have a long, pointed front?",
			Options: []string{"The air pushes against it less.", "The train becomes heavier.", "The air pushes against it more.", "The train is no longer pulled by gravity."},
			answer:  "A",
			why:     "The shape lets air flow past easily, so less force acts against the moving train.",
		},
		{
			Text:    "Ravi pulls back the rubber band of a toy catapult by 2 cm, 4 cm and 6 cm. The same paper ball flies 50 cm, 100 cm and 150 cm. What does this show?",
			Options: []string{"The less the band is stretched, the further the ball flies.", "Stretching the band makes no difference.", "The more the band is stretched, the further the ball flies.", "The ball becomes heavier each time."},
			answer:  "C",
			why:     "A band that is stretched more exerts a bigger force on the ball.",
		},
		{
			Text:    "For which activity do we want as little friction as possible?",
			Options: []string{"Climbing up a rope", "Walking on a wet floor", "Skating across ice", "Holding a glass bottle"},
			answer:  "C",
			why:     "Low friction lets the skates glide easily. The other activities need friction for a good grip.",
		},
		{
			Text:    "An iron toy boat is floating past a strong magnet held beside the water. The boat turns towards the magnet. What did the magnetic force do?",
			Options: []string{"It made the boat lose its mass.", "It turned the boat into a magnet forever.", "It took away the gravity on the boat.", "It changed the direction of the boat."},
			answer:  "D",
			why:     "Magnetic force is a pull that can change the direction of a moving object.",
		},
		{
			Text:    "How does a simple spring balance show that one bag is heavier than another?",
			Options: []string{"The heavier bag stretches the spring less.", "The heavier bag stretches the spring more.", "The heavier bag makes the spring hotter.", "The heavier bag removes the elastic spring force."},
			answer:  "B",
			why:     "A bigger weight pulls the spring down further, giving a higher reading.",
		},
		{
			Text:    "A coin is placed on a board, and one end of the board is slowly lifted. The coin starts to slide at 10 cm on a plastic board, 18 cm on a wooden board and 30 cm on a rubber board. On which board is the friction the greatest?",
			Options: []string{"Plastic board", "Wooden board", "Rubber board", "The friction is the same on all three"},
			answer:  "C",
			why:     "The rubber board had to be lifted the highest before the coin could overcome the friction.",
		},
		{
			Text:    "Why does water in a river flow from the hills down to the sea?",
			Options: []string{"Frictional force pushes it down.", "Gravitational force pulls it down.", "The sea pulls it with magnetic force.", "The fish push it along."},
			answer:  "B",
			why:     "Gravity pulls the water from a higher place to a lower place.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "Light-coloured and dark-coloured moths of the same kind rest on dark tree trunks. Birds eat many more of the light-coloured ones. Why?",
			Options: []string{"The light-coloured moths are easier to see.", "The dark-coloured moths are easier to see.", "The light-coloured moths are harder to catch.", "Birds cannot eat dark things."},
			answer:  "A",
			why:     "The dark moths blend in with the dark trunks, so fewer of them are found and eaten.",
		},
		{
			Text:    "In a food web, mice eat seeds, snakes eat mice, and crows eat both seeds and mice. Which animal eats both plants and animals?",
			Options: []string{"Crow", "Mouse", "Snake", "None of them"},
			answer:  "A",
			why:     "Seeds come from plants and mice are animals, so the crow eats both.",
		},
		{
			Text:    "A hummingbird has a long, thin beak. What does the beak help it to do?",
			Options: []string{"Crack very hard nuts", "Catch large fish", "Dig deep holes in rock", "Reach nectar deep inside flowers"},
			answer:  "D",
			why:     "The shape of a bird's beak is suited to the type of food that it eats.",
		},
		{
			Text:    "Ants, caterpillars, birds and ferns are all found living on one big old tree. What does this show about the tree?",
			Options: []string{"It is a habitat for a community.", "It is a population of birds.", "It is a non-living thing.", "It is a decomposer."},
			answer:  "A",
			why:     "The tree gives many types of living things food and a place to live.",
		},
		{
			Text:    "Global warming is melting ice on land near the North and South Poles. What is one likely effect?",
			Options: []string{"The sea level will fall.", "The sea level will rise.", "The sea will have no salt.", "The land will become larger."},
			answer:  "B",
			why:     "Water from the melted ice flows into the sea, and low-lying land may be flooded.",
		},
		{
			Text:    "Some bears eat a lot in autumn and then sleep for most of the winter. How does this help them?",
			Options: []string{"They avoid having to breathe.", "They make food while they sleep.", "They grow new fur without energy.", "They survive when there is little food."},
			answer:  "D",
			why:     "The bears use the energy stored as fat in their body until food is easy to find again.",
		},
		{
			Text:    "A farmer sprays a chemical that kills most of the insects in a field. After some time, there are fewer birds there. What is the most likely reason?",
			Options: []string{"The birds have more food.", "The birds become decomposers.", "The birds have more places to nest.", "The birds have less food."},
			answer:  "D",
			why:     "Birds that feed on insects must move away or die when there are few insects.",
		},
		{
			Text:    "Which of these is a living factor that affects the guppies in a pond?",
			Options: []string{"The temperature of the water", "The number of bigger fish that eat them", "The amount of light", "The depth of the water"},
			answer:  "B",
			why:     "Predators are living things. Temperature, light and depth are non-living factors.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "A green plant is sealed in a clear box in bright light. A sensor shows that the amount of carbon dioxide in the box is falling. Why?",
			Options: []string{"The plant is giving it out to make food.", "The box is making carbon dioxide.", "The plant has stopped photosynthesis.", "The plant is using it to make food."},
			answer:  "D",
			why:     "In bright light, the plant takes in more carbon dioxide for photosynthesis than it gives out in respiration.",
		},
		{
			Text:    "Iodine is brown, and it turns dark blue when it touches starch. Two leaves are tested. Leaf X turns dark blue and leaf Y stays brown. Both plants had no starch at first. Which leaf was kept in the dark?",
			Options: []string{"Leaf X, because it made starch", "Leaf Y, because it did not make any starch", "Leaf X, because dark leaves turn blue", "Both leaves, because both were tested"},
			answer:  "B",
			why:     "A leaf kept in the dark cannot carry out photosynthesis, so it has no starch to turn the iodine dark blue.",
		},
		{
			Text:    "A girl eats rice and has the energy to run. How did the energy in the rice come from the Sun?",
			Options: []string{"The rice was heated by the Sun after it was cooked.", "The girl took in sunlight through the rice bowl.", "The rice plant used sunlight to make food.", "The soil stored sunlight and gave it to the girl."},
			answer:  "C",
			why:     "The rice plant stored energy from sunlight in its grains, and the girl got this energy by eating them.",
		},
		{
			Text:    "Why are there no green plants living at the bottom of the deep sea?",
			Options: []string{"There is no water there.", "There is too much light there.", "There is no sunlight for them to make food.", "The sea bed has no living things."},
			answer:  "C",
			why:     "Sunlight cannot reach the deep sea, so plants cannot carry out photosynthesis there.",
		},
		{
			Text:    "Which gas do plants and animals use up during respiration?",
			Options: []string{"Carbon dioxide", "Nitrogen", "Helium", "Oxygen"},
			answer:  "D",
			why:     "Oxygen is used to release energy from food. Carbon dioxide is given out.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "A moving bicycle is stopped by its brakes, and the brake pads become hot. What happened to the kinetic energy of the bicycle?",
			Options: []string{"Most of it changed into heat energy.", "Most of it changed into electrical energy.", "Most of it changed into light energy.", "It was stored in the road as food."},
			answer:  "A",
			why:     "Friction between the pads and the wheels changes kinetic energy into heat, and sometimes sound.",
		},
		{
			Text:    "A 1 kg ball and a 3 kg ball are on the same shelf. Which statement is true?",
			Options: []string{"The 1 kg ball has more potential energy.", "Both have the same potential energy.", "The 3 kg ball has more potential energy.", "Neither ball has potential energy."},
			answer:  "C",
			why:     "At the same height, the object with more mass has more potential energy.",
		},
		{
			Text:    "What energy change takes place in a microphone when someone sings into it?",
			Options: []string{"Electrical energy → sound energy", "Sound energy → electrical energy", "Light energy → electrical energy", "Electrical energy → heat energy"},
			answer:  "B",
			why:     "The microphone changes sound into electrical signals. A loudspeaker then changes them back into sound.",
		},
		{
			Text:    "A solar-powered toy car moves fast in bright sunlight but slows down when a cloud covers the Sun. Why?",
			Options: []string{"The solar cell gets less light energy to change into electrical energy.", "The car becomes heavier under a cloud.", "The cloud gives the car more kinetic energy.", "The solar cell changes electrical energy into light energy."},
			answer:  "A",
			why:     "With less light, less electrical energy is produced to turn the wheels.",
		},
		{
			Text:    "Two refrigerators are the same size and work equally well. P uses 300 units of energy a year and Q uses 450 units. Which is better for saving energy?",
			Options: []string{"Q, because it uses more energy for the same job", "P, because it uses less energy for the same job", "Both, because they are the same size", "Neither, because refrigerators do not use energy"},
			answer:  "B",
			why:     "P saves 450 - 300 = 150 units a year compared with Q.",
		},
	}},
}
