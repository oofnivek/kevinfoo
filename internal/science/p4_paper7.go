package science

// p4Paper7 is P4 Science Paper 7. Options are A to D in order.
var p4Paper7 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "The stem of a white flower is split into two halves. One half stands in red water and the other half stands in blue water. What will the petals most likely look like after a day?",
			Options: []string{"Some parts are red and some parts are blue.", "All the petals stay white.", "All the petals turn green.", "All the petals fall off at once."},
			answer:  "A",
			why:     "Each half of the stem carries its own coloured water up to the part of the flower above it.",
		},
		{
			Text:    "Most stems grow above the ground. Which of these is not a job of such a stem?",
			Options: []string{"Holding up the leaves", "Carrying water to the leaves", "Taking in water from the soil", "Supporting the flowers"},
			answer:  "C",
			why:     "Roots take in water from the soil. The stem carries the water and supports the plant.",
		},
		{
			Text:    "Some desert plants have roots that grow many metres down into the ground. How does this help them?",
			Options: []string{"They can get more sunlight.", "They can keep the leaves cool.", "They can stop making food.", "They can reach water deep in the ground."},
			answer:  "D",
			why:     "There is little water near the surface of a desert, so deep roots help the plant to find it.",
		},
		{
			Text:    "A plant was given too much water for weeks and its roots rotted. Its leaves wilted although the soil was wet. Why?",
			Options: []string{"The leaves took in too much sunlight.", "The soil had no water in it.", "The rotten roots could not take in enough water.", "The stem made too much food."},
			answer:  "C",
			why:     "Water in the soil is no use to the leaves if the roots cannot take it in.",
		},
		{
			Text:    "Grass on a field is cut short, but it grows again after some days. Why can it grow again?",
			Options: []string{"The cut pieces join back together.", "Grass does not need leaves, stems or roots.", "The soil changes into new grass.", "Its roots and the lowest parts of the plant are still alive."},
			answer:  "D",
			why:     "Only the tops were cut off. The living parts that were left can grow new leaves.",
		},
	}},
	{Name: "Human body systems", Questions: []Question{
		{
			Text:    "Ken swallowed an orange seed by accident. The seed passed out of his body whole. Why?",
			Options: []string{"The seed moved from his gullet to his lungs.", "His body could not digest the seed.", "The seed was digested in his mouth.", "The seed passed into his blood."},
			answer:  "B",
			why:     "Food that cannot be digested does not pass into the blood. It leaves the body as waste.",
		},
		{
			Text:    "Pupils put soft, wet food in a cloth tube and squeeze it. A liquid passes out through the cloth and into a bowl. The cloth tube is a model of the small intestine. What does the liquid passing through the cloth stand for?",
			Options: []string{"Food being chewed by the teeth", "Digested food passing into the blood", "Food being pushed down the gullet", "Waste leaving the body"},
			answer:  "B",
			why:     "Digested food passes through the wall of the small intestine into the blood, like the liquid passing through the cloth.",
		},
		{
			Text:    "A doctor has to remove a large part of a patient's small intestine. What is the most likely effect?",
			Options: []string{"Less digested food passes into the blood.", "The patient cannot chew food.", "The patient cannot breathe.", "Food stops entering the stomach."},
			answer:  "A",
			why:     "Most digested food is absorbed in the small intestine. A shorter one absorbs less.",
		},
		{
			Text:    "Which body systems are working while we are asleep?",
			Options: []string{"The digestive, respiratory and circulatory systems", "Only the digestive system", "Only the respiratory system", "None of the body systems"},
			answer:  "A",
			why:     "We still breathe, our heart still beats and our food is still being digested while we sleep.",
		},
		{
			Text:    "Part X receives food from the gullet and mixes it with digestive juices. Part Y absorbs water from undigested food. What are X and Y?",
			Options: []string{"X is the mouth and Y is the stomach.", "X is the stomach and Y is the large intestine.", "X is the large intestine and Y is the stomach.", "X is the small intestine and Y is the mouth."},
			answer:  "B",
			why:     "The gullet leads to the stomach. The large intestine absorbs water from undigested food.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "A dry sponge is a solid, but it can be squeezed into a smaller space. Why?",
			Options: []string{"The sponge loses all its mass.", "Air is pushed out of the holes in the sponge.", "The sponge changes into a gas.", "The sponge is not matter."},
			answer:  "B",
			why:     "The holes in the sponge are filled with air. Squeezing pushes the air out.",
		},
		{
			Text:    "A sealed syringe holds 60 ml of air. The plunger is pushed in until the volume is 40 ml. No air escapes. What happens to the mass of the air?",
			Options: []string{"It becomes smaller.", "It becomes bigger.", "It stays the same.", "It becomes zero."},
			answer:  "C",
			why:     "The air is squeezed into a smaller space, but the amount of air does not change.",
		},
		{
			Text:    "How can the volume of a small metal key be measured?",
			Options: []string{"See how much the water level rises when the key is fully under water.", "Put the key on an electronic balance.", "Put a thermometer against the key.", "Find out how long the key takes to sink."},
			answer:  "A",
			why:     "The key pushes away its own volume of water, so the rise in the water level gives its volume.",
		},
		{
			Text:    "Which bag of rice has the greatest mass?",
			Options: []string{"A 950 g bag", "A 1 kg bag", "A 1020 g bag", "A 1.2 kg bag"},
			answer:  "D",
			why:     "1 kg = 1000 g, so 1.2 kg = 1200 g. This is more than 950 g, 1000 g and 1020 g.",
		},
		{
			Text:    "Juice pours slowly and unevenly from a can with one small hole. It pours smoothly after a second hole is made at the top. Why?",
			Options: []string{"The juice becomes lighter.", "The juice changes into a gas.", "The can becomes smaller.", "Air can enter to take the place of the juice."},
			answer:  "D",
			why:     "As juice leaves the can, air needs to take its place. The second hole lets the air in easily.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "Four balls of the same size are in a dimly lit room. They are white, black, dark blue and dark brown. Which ball is the easiest to see against a black wall?",
			Options: []string{"The white ball", "The black ball", "The dark blue ball", "The dark brown ball"},
			answer:  "A",
			why:     "White things reflect more light into our eyes than dark things do.",
		},
		{
			Text:    "Mei paints a black star on a sheet of clear plastic. She holds the sheet between a torch and a wall. What will she see most clearly on the wall?",
			Options: []string{"A bright star in a dark square", "A dark square with no star", "A black and white torch", "A dark star"},
			answer:  "D",
			why:     "The black paint blocks light, but the clear plastic lets most of the light through.",
		},
		{
			Text:    "Which of these objects can make a round shadow?",
			Options: []string{"A cube", "A cone", "A brick", "A square book"},
			answer:  "B",
			why:     "The base of a cone is a circle. When the base faces the light, the shadow is round.",
		},
		{
			Text:    "Two pencils stand at the same distance from a torch. The first is 10 cm tall and its shadow on the screen is 20 cm tall. The second is 5 cm tall. How tall is its shadow?",
			Options: []string{"5 cm", "10 cm", "15 cm", "20 cm"},
			answer:  "B",
			why:     "The first shadow is 2 times as tall as its pencil. At the same spot, the second shadow is 2 × 5 cm = 10 cm.",
		},
		{
			Text:    "How does a mirror in a car help the driver to see the cars behind?",
			Options: []string{"It reflects light from those cars into the driver's eyes.", "It gives out light to those cars.", "It lets light pass through to the front of the car.", "It absorbs light from those cars."},
			answer:  "A",
			why:     "Light travels from the cars behind to the mirror. The mirror then reflects it into the driver's eyes.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "Water is being heated in a beaker on a hot plate. Why should the thermometer not touch the bottom of the beaker when the temperature of the water is taken?",
			Options: []string{"The bottom is always colder than the water.", "The thermometer would cool the hot plate.", "The bottom may be hotter than the water.", "The thermometer would add water to the beaker."},
			answer:  "C",
			why:     "The bottom of the beaker touches the hot plate, so the reading could be too high.",
		},
		{
			Text:    "Cup P has 200 ml of water at 30°C. Cup Q has 200 ml of water at 70°C. Which water has more heat?",
			Options: []string{"The water in P, because it is cooler", "Both have the same heat, because their volumes are the same", "The water in Q, because it is hotter", "Neither, because water cannot have heat"},
			answer:  "C",
			why:     "The amount of water is the same, so the water at the higher temperature has more heat.",
		},
		{
			Text:    "Sara wants to record the temperature of a room every minute for a whole night. Why is a datalogger with a temperature sensor more suitable than an ordinary thermometer?",
			Options: []string{"It can take and store the readings by itself.", "It makes the room warmer.", "It works without measuring anything.", "It can also measure the mass of the air."},
			answer:  "A",
			why:     "A datalogger records readings automatically, so Sara does not have to stay awake to take them.",
		},
		{
			Text:    "Jay wants to find out if a copper rod or a wooden rod conducts heat faster. What should be the same for both rods?",
			Options: []string{"Their material", "The time each takes to become hot", "Their length and thickness", "How well they conduct heat"},
			answer:  "C",
			why:     "In a fair test, only the material should be different. Rods of different sizes would make the test unfair.",
		},
		{
			Text:    "A hot boiled egg is put into a bowl of cool water. What happens to the water?",
			Options: []string{"It loses heat and becomes cooler.", "It gains cold from the egg.", "Its temperature cannot change.", "It gains heat and becomes warmer."},
			answer:  "D",
			why:     "Heat moves from the hot egg to the cooler water until they reach the same temperature.",
		},
	}},
}
