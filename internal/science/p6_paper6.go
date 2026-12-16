package science

// p6Paper6 is P6 Science Paper 6. Options are A to D in order.
var p6Paper6 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "A spring is 10 cm long with no load and 14 cm long with a 200 g load. It stretches evenly and is not damaged. When a bag is hung on it, it is 16 cm long. What is the mass of the bag?",
			Options: []string{"100 g", "250 g", "300 g", "400 g"},
			answer:  "C",
			why:     "The spring stretches 4 cm for 200 g, which is 2 cm for every 100 g. A stretch of 6 cm means 300 g.",
		},
		{
			Text:    "A rock at the top of a slope starts to roll down. Which force makes it move down the slope?",
			Options: []string{"Frictional force", "Elastic spring force", "Gravitational force", "Magnetic force"},
			answer:  "C",
			why:     "Gravity pulls the rock downwards. Friction acts against its movement.",
		},
		{
			Text:    "Why do gymnasts put chalk powder on their hands before holding a bar?",
			Options: []string{"To reduce friction and slide faster", "To increase friction and get a better grip", "To make the bar lighter", "To make their hands magnetic"},
			answer:  "B",
			why:     "The powder keeps their hands dry, so they are less likely to slip.",
		},
		{
			Text:    "A boy on a swing is moving forward. His sister gives him a push in the same direction. What happens to him?",
			Options: []string{"He moves faster.", "He stops at once.", "He moves backwards at once.", "He becomes lighter."},
			answer:  "A",
			why:     "A force in the same direction as the movement speeds an object up.",
		},
		{
			Text:    "The soles of Tim's shoes become thinner after many months of walking. Why?",
			Options: []string{"Gravity makes them melt.", "Magnetic force pulls them apart.", "Friction with the ground wears them out.", "Elastic spring force presses them flat."},
			answer:  "C",
			why:     "The soles rub against the ground at each step, and small bits are worn away.",
		},
		{
			Text:    "Which of these can a push not do?",
			Options: []string{"Make a still ball roll", "Make a rolling ball stop", "Change an iron ball into a wooden ball", "Make a soft ball flatter"},
			answer:  "C",
			why:     "A force can change the movement or shape of an object, but not the material it is made of.",
		},
		{
			Text:    "Lin pulls a box slowly along the same floor. She needs 4 units of force with one book in it, 6 units with two books and 8 units with three books. What does this show?",
			Options: []string{"A heavier box has more friction with the floor.", "A heavier box has less friction with the floor.", "The books remove the friction.", "The mass of the box makes no difference."},
			answer:  "A",
			why:     "As books were added, the box pressed harder on the floor and more force was needed to overcome the friction.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "All the grass in a field is killed by a disease. Rabbits eat the grass and foxes eat the rabbits. What will most likely happen?",
			Options: []string{"Only the foxes will increase in number.", "The rabbits will increase and the foxes will decrease.", "Neither will be affected.", "Both the rabbits and the foxes will decrease in number."},
			answer:  "D",
			why:     "The rabbits lose their food, and then the foxes have fewer rabbits to eat.",
		},
		{
			Text:    "Whales have a thick layer of fat under their skin. How does this help them to live in cold seas?",
			Options: []string{"It helps them to breathe in water.", "It keeps their body warm.", "It lets them make their own food.", "It makes them sink to the sea bed."},
			answer:  "B",
			why:     "Fat is a poor conductor of heat, so it slows down heat loss to the cold water.",
		},
		{
			Text:    "Why does a seashore have a different community from a garden?",
			Options: []string{"All organisms can live anywhere.", "A garden has no living things.", "A seashore has no producers.", "The living conditions in the two places are different."},
			answer:  "D",
			why:     "Organisms live where the water, temperature, light and food suit them.",
		},
		{
			Text:    "How can cutting down many trees add to global warming?",
			Options: []string{"There are fewer trees to take in carbon dioxide.", "There are more trees to take in carbon dioxide.", "There is too much oxygen in the soil.", "The Sun moves closer to the Earth."},
			answer:  "A",
			why:     "Carbon dioxide traps heat. With fewer trees, more of it stays in the air.",
		},
		{
			Text:    "Four identical slices of bread are left in different places for a week. Where will decomposers break down the bread the fastest?",
			Options: []string{"A cold, dry freezer", "A warm, moist cupboard", "A hot, dry oven", "A cold, dry refrigerator"},
			answer:  "B",
			why:     "Bacteria and fungi grow best where it is warm and moist.",
		},
		{
			Text:    "A pangolin rolls up into a tight ball when a predator comes near. What type of adaptation is rolling up?",
			Options: []string{"Behavioural, because it is something the animal does", "Structural, because it is a body part", "Behavioural, because it is a type of food", "It is not an adaptation"},
			answer:  "A",
			why:     "Its hard scales are a structural adaptation, but rolling up is an action.",
		},
		{
			Text:    "In the breeding season, male frogs croak loudly at night. How does this help them?",
			Options: []string{"It helps them to make food.", "It helps female frogs to find them.", "It keeps the water warm.", "It helps them to hide from predators."},
			answer:  "B",
			why:     "The croaking attracts mates, so the frogs can reproduce.",
		},
		{
			Text:    "People catch fish in a sea faster than the fish can reproduce. What will happen if this goes on?",
			Options: []string{"There will be more and more fish.", "There will be fewer and fewer fish.", "The fish will become producers.", "The sea will have more types of fish."},
			answer:  "B",
			why:     "The fish that are caught are not replaced quickly enough, so their number falls.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "Two similar leafy plants were kept in the light. One was watered and the other was not. After some time, the plant without water made much less food. Why?",
			Options: []string{"Water is needed for photosynthesis.", "Water stops photosynthesis.", "Water is made only in the soil by leaves.", "Plants without water have too much light."},
			answer:  "A",
			why:     "Without enough water, the plant cannot carry out photosynthesis well.",
		},
		{
			Text:    "A water plant gives off 10 bubbles a minute in dim light, 25 in bright light and still only 25 in even brighter light. What could explain the last result?",
			Options: []string{"The plant no longer needs water.", "The plant has stopped being alive.", "Light is not used in photosynthesis.", "Something else, such as carbon dioxide, is limiting photosynthesis."},
			answer:  "D",
			why:     "More light helps only if the plant also has enough of the other things that it needs.",
		},
		{
			Text:    "A small animal lives longer in a sealed clear box with a green plant in the light than in the same box without a plant. Both boxes have food and water. Why?",
			Options: []string{"The plant takes away all the oxygen.", "The plant gives out oxygen that the animal needs.", "The plant gives out carbon dioxide that the animal needs.", "The plant keeps the box dark."},
			answer:  "B",
			why:     "The animal uses up oxygen. In the light, the plant takes in carbon dioxide and gives out oxygen.",
		},
		{
			Text:    "How are the gases used and made in photosynthesis different from those in respiration?",
			Options: []string{"Both use oxygen and make carbon dioxide.", "Both use carbon dioxide and make oxygen.", "Photosynthesis uses carbon dioxide and makes oxygen. Respiration does the opposite.", "Photosynthesis uses oxygen and makes nitrogen. Respiration does the opposite."},
			answer:  "C",
			why:     "Respiration uses oxygen and gives out carbon dioxide.",
		},
		{
			Text:    "Why can the orange root of a carrot plant not make food while it is growing in the soil?",
			Options: []string{"It has no water.", "It has too much oxygen.", "It has no chlorophyll and gets no light.", "It is not a living part of the plant."},
			answer:  "C",
			why:     "Photosynthesis needs chlorophyll and light. The root gets its food from the leaves.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "A toy car is released from different heights on a ramp. It travels 40 cm along the floor from a height of 10 cm, 80 cm from 20 cm and 120 cm from 30 cm. Why does it travel further from a greater height?",
			Options: []string{"It starts with less potential energy.", "It has more friction with the floor.", "It starts with more sound energy.", "It starts with more potential energy."},
			answer:  "D",
			why:     "More potential energy changes into more kinetic energy, so the car travels further.",
		},
		{
			Text:    "What useful energy change takes place in an electric kettle?",
			Options: []string{"Electrical energy → heat energy", "Heat energy → electrical energy", "Electrical energy → light energy", "Sound energy → heat energy"},
			answer:  "A",
			why:     "The kettle uses electrical energy to heat the water.",
		},
		{
			Text:    "An archer pulls back the string of a bow and lets go. The arrow flies off. What is the main energy change as the arrow is shot?",
			Options: []string{"Kinetic energy in the bow → light energy of the arrow", "Electrical energy in the bow → kinetic energy of the arrow", "Sound energy in the bow → potential energy of the arrow", "Potential energy in the bow → kinetic energy of the arrow"},
			answer:  "D",
			why:     "The bent bow stores potential energy, which changes into the arrow's kinetic energy.",
		},
		{
			Text:    "A torch has no battery. It lights up while its handle is being turned. What is the main energy change?",
			Options: []string{"Kinetic energy → electrical energy → light energy", "Light energy → electrical energy → kinetic energy", "Potential energy → sound energy → light energy", "Electrical energy → kinetic energy → sound energy"},
			answer:  "A",
			why:     "Turning the handle makes a small machine in the torch produce electricity for the bulb.",
		},
		{
			Text:    "What is one advantage of using sunlight instead of coal to produce electricity?",
			Options: []string{"Solar cells work best at night.", "Sunlight gives off more smoke.", "Coal can be replaced in a few days.", "Sunlight will not be used up as coal will."},
			answer:  "D",
			why:     "Coal takes millions of years to form, so it can run out. Solar cells also do not burn fuel.",
		},
	}},
}
