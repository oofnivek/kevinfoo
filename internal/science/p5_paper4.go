package science

// p5Paper4 is P5 Science Paper 4. Options are A to D in order.
var p5Paper4 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "A plastic bag is tied over a flower bud before it opens, after its anthers have been removed. No fruit forms. Why?",
			Options: []string{"The flower had too much pollen.", "The seeds were dispersed too early.", "No pollen could reach its stigma.", "The ovary had already become a fruit."},
			answer:  "C",
			why:     "Without pollination there is no fertilisation, so no fruit or seeds can form.",
		},
		{
			Text:    "The pod of a plant dries up and suddenly bursts, shooting out its seeds. How are the seeds dispersed?",
			Options: []string{"By water", "By animals eating them", "By splitting open", "By sticking to fur"},
			answer:  "C",
			why:     "The dry pod splits with force and throws the seeds away from the parent plant.",
		},
		{
			Text:    "A flower has 8 egg cells, each in its own ovule. Only 5 of them are fertilised. How many seeds can form?",
			Options: []string{"3", "5", "8", "13"},
			answer:  "B",
			why:     "Each fertilised ovule develops into one seed, so 5 seeds can form.",
		},
		{
			Text:    "Which of these did Ben not get from his parents through reproduction?",
			Options: []string{"His curly hair", "A scar on his knee from a fall", "His dimples", "The colour of his eyes"},
			answer:  "B",
			why:     "The scar was caused by an accident. Curly hair, dimples and eye colour can be passed on from parents.",
		},
		{
			Text:    "How does a sweet, juicy fruit help a plant to disperse its seeds?",
			Options: []string{"The juice helps the fruit to fly.", "The fruit sticks to the feathers of birds.", "Animals eat the fruit and drop the seeds in other places.", "The sweet taste makes the fruit burst."},
			answer:  "C",
			why:     "The fruit attracts animals. They throw the seeds away or pass them out in their droppings.",
		},
		{
			Text:    "An orchard is sprayed with a chemical that kills most of the bees there. What will most likely happen?",
			Options: []string{"Fewer fruits will form.", "More fruits will form.", "The flowers will make more bees.", "The trees will grow spores."},
			answer:  "A",
			why:     "With fewer bees, fewer flowers are pollinated, so fewer fruits form.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "At which of these temperatures is pure water a liquid?",
			Options: []string{"-10°C", "45°C", "120°C", "150°C"},
			answer:  "B",
			why:     "Water is a liquid between 0°C and 100°C. Below 0°C it is ice, and above 100°C it is steam.",
		},
		{
			Text:    "Water in a pot has been boiling for 2 minutes and its temperature is 100°C. It is heated for 3 more minutes, and there is still water in the pot. What is its temperature now?",
			Options: []string{"0°C", "100°C", "103°C", "130°C"},
			answer:  "B",
			why:     "The temperature stays at 100°C while the water boils, because the heat changes the water into steam.",
		},
		{
			Text:    "Two identical ice cubes are taken out of a freezer. One is put on a warm plate and the other on a cool plate. Why does the one on the warm plate melt first?",
			Options: []string{"It gains heat faster.", "It loses heat faster.", "It has more ice to melt.", "It melts at a lower temperature."},
			answer:  "A",
			why:     "Ice needs to gain heat to melt. The warm plate gives heat to the ice more quickly.",
		},
		{
			Text:    "Priya wants to find out how wind affects evaporation. She uses two identical dishes of water. What should be different between them?",
			Options: []string{"The amount of water in each dish", "The temperature of the water in each dish", "The size of each dish", "The speed of the fan blowing on each dish"},
			answer:  "D",
			why:     "She should change only the wind and keep everything else the same.",
		},
		{
			Text:    "Why do we feel cool when water dries on our skin after a swim?",
			Options: []string{"The water gives heat to our skin as it evaporates.", "The water freezes on our skin.", "The water condenses on our skin.", "The water gains heat from our skin as it evaporates."},
			answer:  "D",
			why:     "Water needs heat to evaporate. It takes this heat from our body, so we feel cool.",
		},
		{
			Text:    "A bowl of sea water is covered with clear plastic and left in the sun. Droplets form under the plastic. Why are the droplets not salty?",
			Options: []string{"The plastic turns salt into water.", "The salt is left behind when the water evaporates.", "The salt evaporates before the water.", "The Sun destroys all the salt."},
			answer:  "B",
			why:     "Only water evaporates. The water vapour then condenses on the plastic as fresh water.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "How are the tubes in a plant like the blood vessels in our body?",
			Options: []string{"They pump blood around the plant.", "They digest food.", "They are made of bone.", "They transport substances from one part to another."},
			answer:  "D",
			why:     "Plant tubes carry water and food. Blood vessels carry blood with digested food, oxygen and carbon dioxide.",
		},
		{
			Text:    "The tiny openings of a leaf are on its underside. They are blocked with a thick layer of oil. What will be affected most?",
			Options: []string{"The taking in of water by the roots", "The colour of the flowers", "The length of the stem", "The movement of gases in and out of the leaf"},
			answer:  "D",
			why:     "Gases pass through these openings. Oil blocks them.",
		},
		{
			Text:    "In a plant, substance X moves from the roots up to the leaves. Substance Y is made in the leaves and moves to all other parts. What are X and Y?",
			Options: []string{"X is food and Y is water.", "X is light and Y is water.", "X is water and Y is food.", "X is food and Y is soil."},
			answer:  "C",
			why:     "Roots take in water, and leaves make food.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "What happens to our lungs when we breathe in?",
			Options: []string{"They fill with air and become bigger.", "They fill with blood and stop moving.", "They push out air and become smaller.", "They fill with digested food."},
			answer:  "A",
			why:     "Air enters the lungs, so they expand and our chest becomes bigger.",
		},
		{
			Text:    "Which pair shows what each system passes into the blood?",
			Options: []string{"Digestive system: digested food; respiratory system: oxygen", "Digestive system: oxygen; respiratory system: digested food", "Digestive system: air; respiratory system: water only", "Digestive system: undigested food; respiratory system: nitrogen only"},
			answer:  "A",
			why:     "Digested food enters the blood in the small intestine, and oxygen enters it in the lungs.",
		},
		{
			Text:    "Wei Ling breathes 15 times a minute when she is resting. How many times will she breathe in 4 minutes at this rate?",
			Options: []string{"19", "45", "60", "75"},
			answer:  "C",
			why:     "15 × 4 = 60.",
		},
		{
			Text:    "Hassan breathes out onto a cold mirror and tiny water droplets form on it. What does this show?",
			Options: []string{"Breathed-out air contains no oxygen.", "The mirror contains water.", "Breathed-out air is colder than the mirror.", "Breathed-out air contains water vapour."},
			answer:  "D",
			why:     "Water vapour in his breath loses heat to the cold mirror and condenses.",
		},
		{
			Text:    "The air we breathe in has about 21% oxygen. The air we breathe out has about 16% oxygen. What does this show?",
			Options: []string{"Our body makes oxygen.", "Our body uses all the oxygen in the air.", "Our body takes in some of the oxygen.", "There is no oxygen in breathed-out air."},
			answer:  "C",
			why:     "Some oxygen passes into the blood in the lungs, so less oxygen is breathed out.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "Why are the lights in a home connected in parallel?",
			Options: []string{"Each light can be switched on or off by itself.", "All the lights go off when one blows.", "The lights can work without electricity.", "The lights must all be switched on together."},
			answer:  "A",
			why:     "In parallel, each light has its own path, so one light does not affect the others.",
		},
		{
			Text:    "Which circuit has the brightest bulb? All the batteries and bulbs are identical, the batteries are in series and no bulb blows.",
			Options: []string{"1 battery and 1 bulb", "1 battery and 2 bulbs in series", "1 battery and 3 bulbs in series", "2 batteries and 1 bulb"},
			answer:  "D",
			why:     "More batteries make the current larger. More bulbs in series make it smaller.",
		},
		{
			Text:    "Two bulbs are connected in parallel. The only switch is next to the battery, on the part of the circuit shared by both bulbs. What happens when the switch is opened?",
			Options: []string{"Both bulbs stay lit.", "Both bulbs go out.", "Only the bulb nearer to the switch goes out.", "Both bulbs become brighter."},
			answer:  "B",
			why:     "All the current passes through the shared part, so opening that switch stops the current to both bulbs.",
		},
		{
			Text:    "Why is it dangerous to plug too many appliances into one socket?",
			Options: []string{"The appliances may become too cold.", "The wires may overheat and start a fire.", "The socket may run out of plastic.", "The wires may become insulators."},
			answer:  "B",
			why:     "Too many appliances make a very large current flow, which can overheat the wires.",
		},
		{
			Text:    "The lead of a pencil is not a metal. When it is placed in the gap of a circuit, the bulb lights up. What does this show?",
			Options: []string{"Some materials that are not metals can conduct electricity.", "All materials conduct electricity.", "Only metals can conduct electricity.", "Pencil lead is a battery."},
			answer:  "A",
			why:     "Pencil lead contains graphite, which lets electric current flow through it.",
		},
	}},
}
