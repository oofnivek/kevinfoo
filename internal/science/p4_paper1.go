package science

// p4Paper1 is P4 Science Paper 1. Options are A to D in order.
var p4Paper1 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "Which part of a plant takes in water from the soil?",
			Options: []string{"Leaves", "Flowers", "Roots", "Fruits"},
			answer:  "C",
			why:     "The roots take in water and mineral salts. They also hold the plant firmly in the soil.",
		},
		{
			Text:    "A stem with white flowers was placed in red water. After some hours, the flowers had red streaks. What does this show about the stem?",
			Options: []string{"It carries water to other parts of the plant.", "It makes flowers grow faster.", "It takes in light for the plant.", "It holds the plant firmly in the soil."},
			answer:  "A",
			why:     "The red water travelled up the stem to the flowers.",
		},
		{
			Text:    "Lily removed all the leaves from a plant and kept removing the new ones. After some weeks, the plant died. What is the most likely reason?",
			Options: []string{"It could not take in water from the soil.", "It could not make seeds.", "Its roots had been removed.", "It could not make enough food."},
			answer:  "D",
			why:     "Leaves make most of a plant's food. Without them, the plant used up its stored food and died.",
		},
		{
			Text:    "Many plants have leaves that are broad and flat. How does this help the plant?",
			Options: []string{"The leaves can hold the plant in the soil.", "The leaves can take in more light.", "The leaves can take in water from the soil.", "The leaves can protect the roots."},
			answer:  "B",
			why:     "A large, flat surface takes in more light, which the plant needs to make food.",
		},
	}},
	{Name: "Digestive system", Questions: []Question{
		{
			Text:    "Where does digestion of food begin?",
			Options: []string{"Stomach", "Mouth", "Small intestine", "Large intestine"},
			answer:  "B",
			why:     "Teeth break food into smaller pieces, and saliva starts to digest it.",
		},
		{
			Text:    "Which shows the correct path of food through the digestive system?",
			Options: []string{"Mouth, stomach, gullet, small intestine, large intestine", "Mouth, gullet, small intestine, stomach, large intestine", "Mouth, gullet, stomach, large intestine, small intestine", "Mouth, gullet, stomach, small intestine, large intestine"},
			answer:  "D",
			why:     "Food goes down the gullet to the stomach, then through the small intestine and the large intestine.",
		},
		{
			Text:    "In which organ does most digested food pass into the blood?",
			Options: []string{"Small intestine", "Gullet", "Stomach", "Large intestine"},
			answer:  "A",
			why:     "Digestion is completed in the small intestine. Digested food passes through its walls into the blood.",
		},
		{
			Text:    "What is the main job of the large intestine?",
			Options: []string{"To break food into pieces by chewing", "To mix food with saliva", "To absorb water from undigested food", "To carry food from the mouth to the stomach"},
			answer:  "C",
			why:     "The large intestine takes in water from the undigested food. The waste then leaves the body through the anus.",
		},
		{
			Text:    "Why should we chew our food well before swallowing it?",
			Options: []string{"Chewing turns all the food into waste.", "Smaller pieces of food can be digested faster.", "Chewed food does not need to go to the stomach.", "Chewing takes all the water out of the food."},
			answer:  "B",
			why:     "Smaller pieces have more surface in contact with digestive juices, so they are digested faster.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "Which of these is not matter?",
			Options: []string{"Air", "Water", "Sand", "Shadow"},
			answer:  "D",
			why:     "Matter has mass and takes up space. A shadow has no mass and does not take up space.",
		},
		{
			Text:    "A syringe is filled with air and its opening is sealed. The plunger can still be pushed in a little. What does this show about air?",
			Options: []string{"It has no mass.", "It has a fixed shape.", "It can be compressed.", "It does not take up space."},
			answer:  "C",
			why:     "The same air is squeezed into a smaller space.",
		},
		{
			Text:    "All the water in a tall, narrow glass is poured into a wide bowl. What stays the same?",
			Options: []string{"The volume of the water", "The height of the water", "The shape of the water", "The width of the water"},
			answer:  "A",
			why:     "A liquid takes the shape of its container, but its volume does not change.",
		},
		{
			Text:    "A measuring cylinder has 40 ml of water. When a stone is fully covered by the water, the water level rises to 65 ml. What is the volume of the stone?",
			Options: []string{"15 ml", "25 ml", "65 ml", "105 ml"},
			answer:  "B",
			why:     "65 ml - 40 ml = 25 ml. The stone takes up 25 ml of space.",
		},
		{
			Text:    "Which of these has a fixed shape and a fixed volume at room temperature?",
			Options: []string{"Orange juice", "Cooking oil", "Oxygen", "Coin"},
			answer:  "D",
			why:     "A coin is a solid. Liquids have a fixed volume but no fixed shape, and gases have neither.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "How are we able to see a book in a room lit by a lamp?",
			Options: []string{"The book gives out its own light.", "Our eyes send out light to the book.", "The book reflects light from the lamp into our eyes.", "The book absorbs all the light from the lamp."},
			answer:  "C",
			why:     "We see things that are not light sources when they reflect light into our eyes.",
		},
		{
			Text:    "Which of these is a source of light?",
			Options: []string{"Burning candle", "Moon", "Mirror", "Shiny metal spoon"},
			answer:  "A",
			why:     "A burning candle gives out its own light. The others only reflect light.",
		},
		{
			Text:    "When is a shadow formed?",
			Options: []string{"When an object gives out light", "When light passes through clear air", "When there is no light at all", "When an object blocks light"},
			answer:  "D",
			why:     "Light travels in straight lines. When an object blocks it, a dark area forms behind the object.",
		},
		{
			Text:    "A toy is between a torch and a wall, and its shadow falls on the wall. Only the toy is moved, and it is moved closer to the torch. What happens to the shadow?",
			Options: []string{"It becomes smaller.", "It becomes bigger.", "It stays the same size.", "It becomes coloured."},
			answer:  "B",
			why:     "The closer the toy is to the torch, the more light it blocks, so the shadow is bigger.",
		},
		{
			Text:    "Four sheets of the same size are placed in front of a torch, one at a time. Which sheet will form the darkest shadow?",
			Options: []string{"Clear plastic", "Tracing paper", "Thick cardboard", "Clear glass"},
			answer:  "C",
			why:     "Cardboard does not let light through. The other sheets let some or most of the light pass through.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "A cup of tea at 90°C is left for a whole day in a room that stays at 30°C. What will the temperature of the tea be?",
			Options: []string{"30°C", "50°C", "70°C", "90°C"},
			answer:  "A",
			why:     "The tea loses heat to the cooler room until it reaches room temperature.",
		},
		{
			Text:    "A metal spoon and a wooden spoon have been in the same room all day. Why does the metal spoon feel colder?",
			Options: []string{"It is at a lower temperature.", "It conducts heat away from your hand faster.", "It gives out cold.", "It has no heat."},
			answer:  "B",
			why:     "Both spoons are at room temperature, but metal is a better conductor of heat than wood.",
		},
		{
			Text:    "The metal lid of a glass jar is too tight to open. Why does it help to run hot water over the lid?",
			Options: []string{"The lid contracts and becomes smaller.", "The lid melts.", "The lid becomes lighter.", "The lid expands and becomes looser."},
			answer:  "D",
			why:     "The metal lid gains heat and expands more than the glass, so it is easier to turn.",
		},
		{
			Text:    "Some ice cubes are put into a warm drink. What happens?",
			Options: []string{"Cold moves from the ice to the drink.", "Heat moves from the ice to the drink.", "Heat moves from the drink to the ice.", "No heat moves."},
			answer:  "C",
			why:     "Heat moves from a hotter place to a colder place. The drink loses heat and cools, and the ice gains heat and melts.",
		},
		{
			Text:    "Why are the handles of many cooking pots made of plastic or wood?",
			Options: []string{"They are poor conductors of heat.", "They are good conductors of heat.", "They give out cold.", "They make the food cook faster."},
			answer:  "A",
			why:     "Heat from the pot passes through the handle slowly, so we are less likely to burn our hands.",
		},
		{
			Text:    "A large pot and a small cup both hold water at 80°C. The pot has much more water. Which water has more heat?",
			Options: []string{"The water in the cup, because there is less of it", "Both have the same heat, because their temperatures are the same", "The water in the pot, because there is more of it", "Neither, because only fire has heat"},
			answer:  "C",
			why:     "Heat and temperature are different. At the same temperature, more water has more heat.",
		},
	}},
}
