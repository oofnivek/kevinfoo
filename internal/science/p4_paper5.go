package science

// p4Paper5 is P4 Science Paper 5. Options are A to D in order.
var p4Paper5 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "Many roots are long and have lots of fine branches. How does this help the plant?",
			Options: []string{"They can take in water from more of the soil.", "They can take in more sunlight.", "They can make more flowers.", "They can keep the soil dry for the leaves."},
			answer:  "A",
			why:     "Roots that spread out touch more soil, so they can take in more water.",
		},
		{
			Text:    "Which of these foods is the leaf of a plant?",
			Options: []string{"Carrot", "Radish", "Spinach", "Sugar cane"},
			answer:  "C",
			why:     "We eat the leaves of spinach. Carrots and radishes are roots, and sugar cane is a stem.",
		},
		{
			Text:    "Siti puts a plant in a jar of water to find out how much water its roots take in. She pours a thin layer of oil on top of the water. Why?",
			Options: []string{"To give the plant food", "To stop water from escaping into the air", "To help the roots see light", "To make the water heavier"},
			answer:  "B",
			why:     "With the oil on top, water can leave the jar only through the plant. This makes her results more accurate.",
		},
		{
			Text:    "Which shows the path of water through a plant?",
			Options: []string{"Leaves, stem, roots", "Stem, roots, leaves", "Roots, stem, leaves", "Roots, leaves, stem"},
			answer:  "C",
			why:     "Roots take in water from the soil. The stem then carries it up to the leaves.",
		},
		{
			Text:    "Dan wipes thick dust off the leaves of his potted plant. How does this help the plant?",
			Options: []string{"The roots can grow out of the pot.", "The leaves no longer need light.", "More light can reach the leaves.", "The stem can take in dust as food."},
			answer:  "C",
			why:     "Thick dust blocks some of the light. Leaves need light to make food.",
		},
	}},
	{Name: "Human body systems", Questions: []Question{
		{
			Text:    "Which body system breaks down food into simple substances?",
			Options: []string{"Digestive system", "Respiratory system", "Skeletal system", "Circulatory system"},
			answer:  "A",
			why:     "The digestive system breaks food down so that the body can use it.",
		},
		{
			Text:    "In which of these parts is food not digested?",
			Options: []string{"Mouth", "Stomach", "Small intestine", "Large intestine"},
			answer:  "D",
			why:     "Digestion is completed before the large intestine. The large intestine absorbs water from what is left.",
		},
		{
			Text:    "What does saliva do to the food in our mouth?",
			Options: []string{"It softens the food and starts to digest it.", "It turns the food into waste.", "It carries the food to the lungs.", "It removes all the water from the food."},
			answer:  "A",
			why:     "Saliva makes food soft and easy to swallow. It is also a digestive juice.",
		},
		{
			Text:    "Equal pieces of cooked egg white are left in two tubes in a warm place. One tube has stomach juice and the other has only water. After a day, only the piece in the stomach juice is much smaller. What does this show?",
			Options: []string{"Water breaks down egg white faster.", "Egg white cannot be digested.", "Stomach juice breaks down egg white.", "Egg white absorbs all the stomach juice."},
			answer:  "C",
			why:     "The only difference was the stomach juice, so the juice must have broken down the egg white.",
		},
		{
			Text:    "Grandpa has lost many of his teeth. Why is porridge easier for him to eat than nuts?",
			Options: []string{"Porridge does not pass through the stomach.", "Porridge is soft and needs little chewing.", "Porridge does not need to be swallowed.", "Nuts cannot enter the gullet."},
			answer:  "B",
			why:     "Teeth break hard food into small pieces. Soft food can be swallowed safely with less chewing.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "Which unit is used to measure volume?",
			Options: []string{"Gram (g)", "Degree Celsius (°C)", "Kilogram (kg)", "Millilitre (ml)"},
			answer:  "D",
			why:     "Volume is the amount of space something takes up. Grams and kilograms measure mass.",
		},
		{
			Text:    "An empty beaker has a mass of 120 g. With some oil in it, the total mass is 200 g. What is the mass of the oil?",
			Options: []string{"80 g", "100 g", "120 g", "320 g"},
			answer:  "A",
			why:     "200 g - 120 g = 80 g.",
		},
		{
			Text:    "Which of these is matter?",
			Options: []string{"Heat", "Oxygen", "Sound", "Light"},
			answer:  "B",
			why:     "Oxygen is a gas. It has mass and takes up space. Heat, sound and light do not.",
		},
		{
			Text:    "A steel ball and a rubber ball are solid and have the same volume. The steel ball has a mass of 80 g and the rubber ball has a mass of 12 g. What does this show?",
			Options: []string{"Things with the same volume can have different masses.", "Things with the same volume always have the same mass.", "The rubber ball takes up less space.", "The steel ball is not matter."},
			answer:  "A",
			why:     "Volume is the space taken up, and mass is the amount of matter. They are not the same thing.",
		},
		{
			Text:    "An open, empty bottle is pushed under water. Bubbles come out as water goes in. What are the bubbles?",
			Options: []string{"Water changing into glass", "Air that was inside the bottle", "Light leaving the bottle", "Empty space with nothing in it"},
			answer:  "B",
			why:     "The bottle was full of air. Water takes its place as the air bubbles out.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "Which group has only sources of light?",
			Options: []string{"The Sun, the Moon and a mirror", "The Sun, a firefly and a lit candle", "A lit lamp, a window and a diamond", "A firefly, a shiny coin and a lit candle"},
			answer:  "B",
			why:     "The Sun, a firefly and a lit candle all give out their own light. The Moon, mirrors, windows, diamonds and coins do not.",
		},
		{
			Text:    "A flagpole has a long shadow early in the morning and a short shadow at noon. Why does the length of the shadow change?",
			Options: []string{"The flagpole becomes shorter.", "The flagpole gives out more light at noon.", "The shadow loses heat.", "The Sun's position in the sky changes."},
			answer:  "D",
			why:     "When the Sun is low, the shadow is long. When the Sun is high, the shadow is short.",
		},
		{
			Text:    "Ali wants to make a shadow of his hand on a wall. In which order should the things be placed?",
			Options: []string{"Torch, hand, wall", "Hand, torch, wall", "Torch, wall, hand", "Hand, wall, torch"},
			answer:  "A",
			why:     "The hand must be between the torch and the wall so that it blocks light going to the wall.",
		},
		{
			Text:    "A sheet of frosted glass makes a faint shadow, but a sheet of metal of the same size makes a dark one. Why?",
			Options: []string{"Frosted glass blocks all the light.", "Frosted glass gives out its own light.", "Frosted glass blocks only some of the light.", "Metal lets more light pass through."},
			answer:  "C",
			why:     "Some light passes through the frosted glass and reaches the shadow area, so the shadow is not so dark.",
		},
		{
			Text:    "Four square cards are placed facing a torch, one at a time, at the same spot. Their sides are 4 cm, 6 cm, 8 cm and 10 cm long. Which card makes the biggest shadow on the screen?",
			Options: []string{"The 4 cm card", "The 6 cm card", "The 8 cm card", "The 10 cm card"},
			answer:  "D",
			why:     "At the same spot, a bigger card blocks more light and makes a bigger shadow.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "A cold can of drink is taken out of the refrigerator and left on a table in a warm room. Why does the drink become warmer?",
			Options: []string{"It loses heat to the warmer surroundings.", "It gains heat from the warmer surroundings.", "It gives out cold to the room.", "It makes its own heat."},
			answer:  "B",
			why:     "Heat moves from the warmer air and table to the colder can.",
		},
		{
			Text:    "Which instrument should be used to find out how hot some soup is?",
			Options: []string{"Beam balance", "Thermometer", "Measuring cylinder", "Stopwatch"},
			answer:  "B",
			why:     "A thermometer measures temperature.",
		},
		{
			Text:    "A table tennis ball has a dent but no hole. When it is put in hot water, the dent pops out. Why?",
			Options: []string{"The air inside loses heat and contracts.", "Hot water fills the ball.", "The air inside changes into water.", "The air inside gains heat and expands."},
			answer:  "D",
			why:     "The air takes up more space when it expands, so it pushes the dent out.",
		},
		{
			Text:    "Which group has only sources of heat?",
			Options: []string{"The Sun, a blanket and an ice cube", "A lit stove, a sweater and a metal spoon", "A burning candle, a thermometer and a wooden box", "The Sun, a lit stove and a burning candle"},
			answer:  "D",
			why:     "The Sun, a lit stove and a burning candle all give out heat. A blanket and a sweater only slow down heat loss.",
		},
		{
			Text:    "Why do we put a hot pot on a thick wooden mat instead of straight onto the table?",
			Options: []string{"Wood is a good conductor, so the table stays cold.", "Wood gives out cold, so the pot cools at once.", "Wood is a poor conductor, so less heat reaches the table.", "Wood takes away the mass of the pot."},
			answer:  "C",
			why:     "Heat passes through the wooden mat slowly, so the table is protected.",
		},
	}},
}
