package science

// p5Paper3 is P5 Science Paper 3. Options are A to D in order.
var p5Paper3 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "Which organs in a man's body produce sperms?",
			Options: []string{"Ovaries", "Testes", "Lungs", "Kidneys"},
			answer:  "B",
			why:     "The testes produce sperms, which are the male reproductive cells.",
		},
		{
			Text:    "The flowers of a grass have long, feathery stigmas that hang outside the flower. How does this help the plant?",
			Options: []string{"The stigmas can catch pollen carried by the wind.", "The stigmas can attract birds with a sweet smell.", "The stigmas can make nectar.", "The stigmas can take in water from the soil."},
			answer:  "A",
			why:     "The feathery shape has a large surface, so it is more likely to catch pollen in the air.",
		},
		{
			Text:    "A coconut has a thick, fibrous husk full of air spaces. How does this help to disperse it?",
			Options: []string{"It lets the wind lift the coconut.", "It sticks to the fur of animals.", "It helps the coconut to float on water.", "It makes the coconut burst open in the air."},
			answer:  "C",
			why:     "The husk keeps the coconut afloat, so the sea can carry it to other places.",
		},
		{
			Text:    "A fruit has many tiny hooks on its surface. How do the hooks help to disperse the seeds?",
			Options: []string{"They help the fruit to float.", "They make the fruit taste sweet.", "They cling to the fur of passing animals.", "They help the fruit to fly."},
			answer:  "C",
			why:     "The animal carries the fruit away. The fruit drops off somewhere else.",
		},
		{
			Text:    "Where are the spores of many ferns found?",
			Options: []string{"On the underside of the leaves", "Inside the flowers", "Inside the fruits", "On the petals"},
			answer:  "A",
			why:     "Ferns do not have flowers or fruits. Their spores grow in small groups under the leaves.",
		},
		{
			Text:    "Five seeds were planted in pot P and fifty in pot Q. The pots were the same size and got the same water and light. After a month, most plants in P were taller than those in Q. Why?",
			Options: []string{"The plants in Q had to compete more.", "The plants in P had less space each.", "The seeds in Q were not living things.", "The plants in P did not need light."},
			answer:  "A",
			why:     "Pot Q was crowded, so each plant got less water, light and space.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "Water at 0°C keeps losing heat in a freezer. What change happens to it?",
			Options: []string{"It melts into ice.", "It freezes into ice.", "It evaporates into steam.", "It condenses into water vapour."},
			answer:  "B",
			why:     "Freezing is the change from a liquid to a solid when heat is lost.",
		},
		{
			Text:    "Why does a bathroom mirror become misty after someone takes a hot shower?",
			Options: []string{"Water evaporates from inside the mirror.", "Water vapour condenses on the cooler mirror.", "The mirror melts a little.", "Ice forms on the mirror."},
			answer:  "B",
			why:     "Warm water vapour touches the cooler mirror, loses heat and becomes tiny droplets.",
		},
		{
			Text:    "Two identical wet towels are hung up with no wind. One is in a hot place and the other is in a cool place. Why does the towel in the hot place dry first?",
			Options: []string{"Water evaporates faster at a lower temperature.", "The towel in the hot place has more water.", "The towel in the hot place has a larger surface.", "Water evaporates faster at a higher temperature."},
			answer:  "D",
			why:     "Only the temperature is different. A higher temperature speeds up evaporation.",
		},
		{
			Text:    "Which statement about water vapour is true?",
			Options: []string{"It is a white liquid.", "It is a cold solid.", "It is found only inside kettles.", "It is a gas that we cannot see."},
			answer:  "D",
			why:     "Water vapour is water in the gas state. It is in the air around us, but it cannot be seen.",
		},
		{
			Text:    "When does rain fall from a cloud?",
			Options: []string{"When water droplets join together and become too heavy", "When water droplets change into a gas", "When the cloud gains mass from the Sun", "When the cloud touches the sea"},
			answer:  "A",
			why:     "Tiny droplets in a cloud join to form bigger, heavier drops, which fall as rain.",
		},
		{
			Text:    "Why is the water cycle important to living things on land?",
			Options: []string{"It stops all water from evaporating.", "It turns all rivers into sea water.", "It uses up all the water on Earth.", "It keeps giving them fresh water."},
			answer:  "D",
			why:     "Rain brings back fresh water to the land, where plants, animals and people can use it.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "Which parts of a plant receive food made by the leaves?",
			Options: []string{"All the living parts of the plant", "Only the roots", "Only the flowers", "Only the leaves that made it"},
			answer:  "A",
			why:     "All living parts need food, so the food-carrying tubes bring it to every part.",
		},
		{
			Text:    "A plant has two similar young fruits on its stem. A ring with the food-carrying tubes is removed from the stem between the fruits. The fruit above the ring has leaves near it, but there are no leaves below the ring. Which fruit will grow bigger?",
			Options: []string{"The fruit below the ring", "The fruit above the ring", "Both will grow equally big", "Neither, because both lose all their water"},
			answer:  "B",
			why:     "Food from the leaves reaches the fruit above the ring, but it cannot pass the ring to the fruit below.",
		},
		{
			Text:    "The water-carrying tubes in a plant's stem are blocked. What will happen to the leaves first?",
			Options: []string{"They will grow bigger.", "They will turn into flowers.", "They will store more water.", "They will wilt."},
			answer:  "D",
			why:     "Water cannot reach the leaves, so they droop.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "Limewater turns cloudy when carbon dioxide passes through it. Ravi blows into limewater through a straw and it turns cloudy quickly. With the same amount of ordinary air, it stays clear for much longer. What does this show?",
			Options: []string{"Breathed-out air has no carbon dioxide.", "Breathed-out air has more carbon dioxide than ordinary air.", "Ordinary air has more carbon dioxide than breathed-out air.", "Breathed-out air is made up only of oxygen."},
			answer:  "B",
			why:     "The quicker the limewater turns cloudy, the more carbon dioxide there is.",
		},
		{
			Text:    "How do the hairs in our nose help us?",
			Options: []string{"They trap dust in the air.", "They pump air into the lungs.", "They carry oxygen to the blood.", "They stop all air from entering."},
			answer:  "A",
			why:     "The hairs trap dust, so the air that reaches the lungs is cleaner.",
		},
		{
			Text:    "Why do our muscles need more oxygen when we exercise?",
			Options: []string{"To make more carbon dioxide for us to breathe in", "To digest food inside the muscles", "To release more energy from food", "To keep the blood from flowing"},
			answer:  "C",
			why:     "The body uses oxygen to release energy from digested food. Working muscles need more energy.",
		},
		{
			Text:    "How is the blood leaving the lungs different from the blood entering the lungs?",
			Options: []string{"It has more carbon dioxide.", "It has no digested food or oxygen.", "It is no longer a liquid.", "It has more oxygen."},
			answer:  "D",
			why:     "Blood gains oxygen and loses carbon dioxide in the lungs.",
		},
		{
			Text:    "Why does a fish die if it is out of water for too long?",
			Options: []string{"Its lungs fill up with air.", "Its gills take in too much food.", "There is no oxygen in the air.", "Its gills cannot take in enough oxygen from the air."},
			answer:  "D",
			why:     "Gills work in water. Out of water they stick together and cannot take in enough oxygen.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "Three bulbs are connected in series to a battery. One bulb blows. What happens to the other two?",
			Options: []string{"Both stay lit.", "Both become brighter.", "Both go out.", "Only one goes out."},
			answer:  "C",
			why:     "There is only one path in a series circuit. The blown bulb leaves a gap, so no current flows.",
		},
		{
			Text:    "A circuit has a battery, a bulb, wires and a switch. Which of these will not stop the bulb from lighting up?",
			Options: []string{"Removing the battery", "Closing the switch", "Cutting a wire", "Using a blown bulb"},
			answer:  "B",
			why:     "Closing the switch completes the circuit. The other three stop the current from flowing.",
		},
		{
			Text:    "Which is the best way to save electricity at home?",
			Options: []string{"Leaving the television on all night", "Keeping the refrigerator door open", "Switching off the lights when nobody is in the room", "Switching on every fan when one is enough"},
			answer:  "C",
			why:     "Lights that nobody is using waste electricity.",
		},
		{
			Text:    "A torch needs two batteries in series. Jo puts one of them in the wrong way round. What will most likely happen?",
			Options: []string{"The torch will be twice as bright.", "The torch will not light up.", "The torch will light up as usual.", "The bulb will blow at once."},
			answer:  "B",
			why:     "The two batteries work against each other, so there is no current to light the bulb.",
		},
		{
			Text:    "Materials P, Q, R and S are placed one at a time in the gap of a circuit. The bulb lights up with P, Q and S but not with R. Which material is best for the handle of an electrician's screwdriver?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "C",
			why:     "R does not conduct electricity, so it can protect the electrician from a shock.",
		},
	}},
}
