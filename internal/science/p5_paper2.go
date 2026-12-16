package science

// p5Paper2 is P5 Science Paper 2. Options are A to D in order.
var p5Paper2 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "Which organs in a woman's body produce eggs?",
			Options: []string{"Lungs", "Kidneys", "Testes", "Ovaries"},
			answer:  "D",
			why:     "The ovaries produce eggs, which are the female reproductive cells.",
		},
		{
			Text:    "A flower has large, bright petals, a sweet smell and nectar. How is it most likely pollinated?",
			Options: []string{"By wind", "By insects", "By water", "By splitting open"},
			answer:  "B",
			why:     "Bright petals, scent and nectar attract insects, which carry pollen from flower to flower.",
		},
		{
			Text:    "Which part of a flower develops into a fruit after fertilisation?",
			Options: []string{"Petal", "Anther", "Stigma", "Ovary"},
			answer:  "D",
			why:     "The ovary becomes the fruit, with the seeds inside it.",
		},
		{
			Text:    "A fruit is very light and has a thin, flat wing. How is it most likely dispersed?",
			Options: []string{"By animals eating it", "By wind", "By water", "By bursting open"},
			answer:  "B",
			why:     "The wing keeps the light fruit in the air for longer, so the wind can carry it further.",
		},
		{
			Text:    "Why is it useful for seeds to be scattered far from the parent plant?",
			Options: []string{"The young plants are less crowded.", "The seeds do not need water.", "The parent plant can make pollen again.", "The seeds can stay in the fruit forever."},
			answer:  "A",
			why:     "Young plants that are spread out compete less for water, light and space.",
		},
		{
			Text:    "How is fertilisation in humans similar to fertilisation in flowering plants?",
			Options: []string{"Pollen is needed.", "It happens in the soil.", "A male cell fuses with a female cell.", "The wind carries the eggs."},
			answer:  "C",
			why:     "In both, a male reproductive cell fuses with a female reproductive cell.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "At what temperature does pure water boil?",
			Options: []string{"0°C", "37°C", "50°C", "100°C"},
			answer:  "D",
			why:     "Water boils and changes into steam at 100°C, which is called its boiling point.",
		},
		{
			Text:    "How is evaporation different from boiling?",
			Options: []string{"Evaporation happens only at 100°C.", "Evaporation can happen below 100°C.", "Evaporation changes a gas into a liquid.", "Evaporation happens only when water loses heat."},
			answer:  "B",
			why:     "Water can evaporate at any temperature between 0°C and 100°C. It boils at 100°C.",
		},
		{
			Text:    "The same amount of water is poured into a wide plate and a narrow bottle. They are left side by side, uncovered. Why does the plate dry up first?",
			Options: []string{"It has more water.", "Its water is colder.", "More of its water surface is exposed to the air.", "Its water turns into ice."},
			answer:  "C",
			why:     "Evaporation takes place at the surface, so a larger exposed surface means faster evaporation.",
		},
		{
			Text:    "How are clouds formed?",
			Options: []string{"Water vapour cools and condenses into tiny droplets.", "Water droplets gain heat and become a gas.", "Ice on the ground melts into rivers.", "Smoke turns into rainwater."},
			answer:  "A",
			why:     "High in the sky it is cooler, so water vapour loses heat and condenses.",
		},
		{
			Text:    "Ice at 0°C is gently heated. Its temperature stays at 0°C until all the ice has melted. Why?",
			Options: []string{"The ice does not gain any heat.", "The heat is used to change the ice into water.", "The ice is losing heat.", "The thermometer cannot show more than 0°C."},
			answer:  "B",
			why:     "While a substance is melting, the heat it gains is used to change its state.",
		},
		{
			Text:    "A factory pours harmful waste into a river. What is the most likely effect?",
			Options: []string{"The river water becomes cleaner.", "The river water freezes.", "Fish and water plants in the river may die.", "More fish come to live in the river."},
			answer:  "C",
			why:     "Harmful waste pollutes the water and can kill the living things in it.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "A stem is left in red-coloured water for a few hours and then cut across. Some small red spots are seen on the cut end. What are the red spots?",
			Options: []string{"Water-carrying tubes", "Food-carrying tubes", "Seeds", "Root tips"},
			answer:  "A",
			why:     "The coloured water travels up the stem through the water-carrying tubes and stains them.",
		},
		{
			Text:    "A ring of bark with the food-carrying tubes is removed from a stem. The water-carrying tubes are left. After some weeks, the part just above the ring is swollen. Why?",
			Options: []string{"Water from the roots collects below the ring.", "Food from the leaves collects above the ring.", "The leaves stop making food at once.", "The roots send food up to the leaves."},
			answer:  "B",
			why:     "Food moving down from the leaves cannot pass the ring, so it builds up above it.",
		},
		{
			Text:    "In another plant, only the food-carrying tubes in a ring around the stem are removed. Why do the leaves above the ring stay fresh and not wilt in the next few days?",
			Options: []string{"Water can still reach them.", "They no longer need water.", "They get food from the soil.", "They take in water from the bark."},
			answer:  "A",
			why:     "The water-carrying tubes are not damaged, so water still travels up to the leaves.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "Which gas do our lungs remove from the blood so that we can breathe it out?",
			Options: []string{"Oxygen", "Nitrogen", "Carbon dioxide", "Helium"},
			answer:  "C",
			why:     "The body produces carbon dioxide. The blood carries it to the lungs to be breathed out.",
		},
		{
			Text:    "What do blood vessels do?",
			Options: []string{"They pump blood out of the heart.", "They breathe in air.", "They digest food.", "They carry blood to and from all parts of the body."},
			answer:  "D",
			why:     "Blood vessels are tubes in which blood flows. The heart does the pumping.",
		},
		{
			Text:    "Which of these does blood carry?",
			Options: []string{"Digested food, oxygen and carbon dioxide", "Oxygen only", "Digested food only", "Undigested food and bones"},
			answer:  "A",
			why:     "Blood brings digested food and oxygen to the body and takes carbon dioxide away.",
		},
		{
			Text:    "Why does blood flow from the heart to the lungs?",
			Options: []string{"To pick up oxygen and give out carbon dioxide", "To pick up digested food and give out water", "To be mixed with digestive juices", "To pick up carbon dioxide and give out oxygen"},
			answer:  "A",
			why:     "In the lungs, oxygen passes into the blood and carbon dioxide passes out of it.",
		},
		{
			Text:    "Ana's heart beat 80 times a minute at rest, 100 times a minute when walking and 140 times a minute when running. What does this show?",
			Options: []string{"Her heart beat slower when she was more active.", "Her heart stopped when she was resting.", "Exercise made no difference to her heart.", "Her heart beat faster when she was more active."},
			answer:  "D",
			why:     "Her muscles needed more oxygen and digested food, so her heart pumped blood faster.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "Why are electrical wires covered with plastic?",
			Options: []string{"Plastic conducts electricity better than copper.", "Plastic gives energy to the wire.", "Plastic does not conduct electricity, so the wire is safer to touch.", "Plastic makes the current larger."},
			answer:  "C",
			why:     "Plastic is an electrical insulator. It protects us from electric shocks.",
		},
		{
			Text:    "One bulb is connected to a battery. A second identical bulb is added in series. What happens to the first bulb?",
			Options: []string{"It becomes brighter.", "It stays just as bright.", "It becomes dimmer.", "It goes out."},
			answer:  "C",
			why:     "More bulbs in series make the current smaller, so each bulb is dimmer.",
		},
		{
			Text:    "Two bulbs are connected in parallel to a battery. One bulb blows. What happens to the other bulb?",
			Options: []string{"It stays lit.", "It goes out at once.", "It blows too.", "It flashes on and off."},
			answer:  "A",
			why:     "Each bulb has its own path to the battery, so current can still flow through the other bulb.",
		},
		{
			Text:    "Why should we not touch electrical switches with wet hands?",
			Options: []string{"The switch may become too cold.", "The water will use up the electricity.", "The light will become dimmer.", "We may get an electric shock."},
			answer:  "D",
			why:     "Water on our hands can let electric current pass to our body.",
		},
		{
			Text:    "Tim puts different objects in the gap of a circuit. The bulb lights up with a steel spoon but not with a rubber eraser. What does this show?",
			Options: []string{"The spoon is an insulator and the eraser is a conductor.", "The spoon is a conductor and the eraser is an insulator.", "Both objects are conductors.", "Both objects are insulators."},
			answer:  "B",
			why:     "Current flows through a conductor, such as steel, but not through an insulator, such as rubber.",
		},
	}},
}
