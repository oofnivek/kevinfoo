package science

// p4Paper6 is P4 Science Paper 6. Options are A to D in order.
var p4Paper6 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "Some small plants float freely on a pond, with their roots hanging in the water. Which job do these roots not do?",
			Options: []string{"Take in water", "Grow longer", "Hold the plant in the soil", "Help to keep the plant alive"},
			answer:  "C",
			why:     "The roots do not reach the soil, so they cannot hold the plant in it. They still take in water.",
		},
		{
			Text:    "Kai moves a young plant to a bigger pot. Why should he be careful not to break its roots?",
			Options: []string{"Broken roots make too much food.", "Broken roots turn into leaves.", "The plant will have too many flowers.", "Damaged roots take in less water."},
			answer:  "D",
			why:     "If many roots are broken, the plant may not get enough water and may wilt.",
		},
		{
			Text:    "Pupils want to look closely at the leaves of plants in the school garden. Which way shows the most care for the plants?",
			Options: []string{"Plucking all the young leaves", "Looking at the leaves with a magnifying glass", "Pulling up the plants by their roots", "Bending the stems until they break"},
			answer:  "B",
			why:     "They can see the leaves clearly without harming the plants.",
		},
		{
			Text:    "Some orchids grow high up on tree branches. Their roots wrap tightly around the branch. How does this help the orchid?",
			Options: []string{"It keeps the orchid firmly in place.", "It makes the tree grow flowers.", "It stops light from reaching the orchid.", "It lets the roots reach the ground quickly."},
			answer:  "A",
			why:     "The roots hold on to the branch, so the orchid does not fall off.",
		},
		{
			Text:    "Mei pulled out three similar plants. The one with 4 cm roots needed a pull of 5 units, the one with 8 cm roots needed 10 units and the one with 12 cm roots needed 15 units. What do her results show?",
			Options: []string{"Plants with shorter roots were harder to pull out.", "Plants with longer roots were harder to pull out.", "All the plants were equally hard to pull out.", "Roots do not hold plants in the soil."},
			answer:  "B",
			why:     "The pull needed went up from 5 to 10 to 15 units as the roots got longer.",
		},
	}},
	{Name: "Human body systems", Questions: []Question{
		{
			Text:    "Food stays in the stomach for a few hours. Ben finishes his lunch at 1 p.m. Where will most of it be at 1.30 p.m.?",
			Options: []string{"In his stomach", "In his mouth", "In his gullet", "In his large intestine"},
			answer:  "A",
			why:     "Food passes through the mouth and gullet in a short time, then stays in the stomach for a few hours.",
		},
		{
			Text:    "Which two systems work together to get digested food to all parts of the body?",
			Options: []string{"Digestive and skeletal systems", "Respiratory and muscular systems", "Digestive and circulatory systems", "Skeletal and muscular systems"},
			answer:  "C",
			why:     "The digestive system breaks down the food. The circulatory system carries the digested food in the blood.",
		},
		{
			Text:    "Even when a person is lying down, swallowed food still moves to the stomach. What does this show about the gullet?",
			Options: []string{"It digests all the food.", "It pushes the food along.", "It is always empty.", "It absorbs the food into the blood."},
			answer:  "B",
			why:     "The food is not just falling down. The gullet squeezes to push it towards the stomach.",
		},
		{
			Text:    "The ribs form a cage around the heart and lungs. Which job of the skeletal system does this show?",
			Options: []string{"Digesting food", "Protecting organs", "Taking in oxygen", "Pumping blood"},
			answer:  "B",
			why:     "The hard ribs protect the soft heart and lungs from knocks.",
		},
		{
			Text:    "Which group has only parts of the digestive system?",
			Options: []string{"Stomach, heart, small intestine", "Mouth, lungs, stomach", "Gullet, stomach, large intestine", "Skull, gullet, small intestine"},
			answer:  "C",
			why:     "The heart is in the circulatory system, the lungs are in the respiratory system and the skull is in the skeletal system.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "How should Tom read the volume of water in a measuring cylinder on a table?",
			Options: []string{"With his eyes above the cylinder", "With his eyes below the table", "With his eyes level with the water surface", "While he is shaking the cylinder"},
			answer:  "C",
			why:     "Looking from above or below gives a wrong reading.",
		},
		{
			Text:    "A half-filled bottle of water is tilted and held still. What is the surface of the water like?",
			Options: []string{"Tilted at the same angle as the bottle", "Curved like a ball", "Standing straight up and down", "Flat and level"},
			answer:  "D",
			why:     "Water flows to fit its container, and its surface settles level.",
		},
		{
			Text:    "A jar is filled to the top with marbles, but some water can still be poured in without spilling. Why?",
			Options: []string{"The marbles have no volume.", "The marbles melt in the water.", "Water does not take up space.", "There are spaces with air between the marbles."},
			answer:  "D",
			why:     "The water pushes out the air and fills the spaces between the marbles.",
		},
		{
			Text:    "A measuring cylinder has 48 ml of water. Six identical marbles are dropped in and covered by the water. The water level rises to 60 ml. What is the volume of one marble?",
			Options: []string{"2 ml", "6 ml", "10 ml", "12 ml"},
			answer:  "A",
			why:     "The six marbles take up 60 ml - 48 ml = 12 ml. One marble takes up 12 ml ÷ 6 = 2 ml.",
		},
		{
			Text:    "Which group has only liquids at room temperature?",
			Options: []string{"Milk, cooking oil, honey", "Milk, sand, vinegar", "Oxygen, honey, water", "Cooking oil, glass, milk"},
			answer:  "A",
			why:     "Milk, cooking oil and honey have a fixed volume but no fixed shape. Sand and glass are solids, and oxygen is a gas.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "In a dark room, Ravi can see the picture on a switched-on television but not a book beside it that is facing the same way. Why?",
			Options: []string{"The book gives out too much light.", "The television gives out its own light.", "The television is bigger than the book.", "The book lets all light pass through it."},
			answer:  "B",
			why:     "The television is a source of light. The book is not, and very little light falls on it.",
		},
		{
			Text:    "Why is it shady under a big tree on a sunny day?",
			Options: []string{"The leaves give out dark light.", "The trunk absorbs all the light in the park.", "Sunlight bends around the tree.", "The leaves and branches block some of the sunlight."},
			answer:  "D",
			why:     "Light travels in straight lines, so the area behind the leaves and branches gets less light.",
		},
		{
			Text:    "A thin square card faces a torch and makes a square shadow on a wall. The card is then turned so that only its thin edge faces the torch. What does the shadow look like?",
			Options: []string{"A bigger square", "A circle", "A triangle", "A thin line"},
			answer:  "D",
			why:     "Only the thin edge blocks the light now, so the shadow is very narrow.",
		},
		{
			Text:    "Lin shines a torch at a light sensor through tracing paper. The reading is 400 units with one sheet, 200 units with two sheets and 100 units with three sheets. What do the results show?",
			Options: []string{"More sheets let less light pass through.", "More sheets let more light pass through.", "The number of sheets makes no difference.", "Tracing paper gives out light."},
			answer:  "A",
			why:     "The reading goes down as sheets are added, so less light reaches the sensor.",
		},
		{
			Text:    "A lamp makes a shadow of a vase on a wall. The lamp is the only light in the room. What happens to the shadow when the lamp is switched off?",
			Options: []string{"It becomes bigger, because the room is darker.", "It can no longer be seen, because there is no light to block.", "It becomes brighter, because the vase gives out light.", "It stays the same, because the vase has not moved."},
			answer:  "B",
			why:     "A shadow is a dark area beside a lit area. Without light, there is no shadow to see.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "The same amount of hot water at 90°C was poured into four closed cups of the same size, each made of a different material. After 20 minutes, the water was at 70°C in P, 55°C in Q, 62°C in R and 48°C in S. Which cup is best for keeping drinks hot?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "A",
			why:     "The water in P stayed the hottest, so P lost heat the most slowly.",
		},
		{
			Text:    "Bottles of drink are not filled right to the top. Why is a small space left?",
			Options: []string{"The drink needs room to contract if it becomes cold.", "The space makes the drink colder.", "The drink needs room to expand if it becomes warm.", "The space stops the drink from having mass."},
			answer:  "C",
			why:     "Liquids expand when they gain heat. Without the space, a full bottle could leak or break.",
		},
		{
			Text:    "Why is the base of a frying pan made of metal?",
			Options: []string{"Metal stops heat from reaching the food.", "Metal makes its own heat.", "Metal conducts heat to the food quickly.", "Metal never becomes hot."},
			answer:  "C",
			why:     "Metals are good conductors of heat, so heat from the stove reaches the food quickly.",
		},
		{
			Text:    "A metal block at 40°C is placed against another metal block at 40°C. What happens?",
			Options: []string{"The bigger block takes all the heat.", "One becomes 80°C and the other becomes 0°C.", "Both blocks rise to 80°C at once.", "Neither block heats up the other."},
			answer:  "D",
			why:     "Heat flows from a hotter object to a colder one. These blocks are equally hot, so neither gains heat from the other.",
		},
		{
			Text:    "Melted wax drips down the side of a burning candle and becomes hard. Why does it become hard?",
			Options: []string{"It gains heat and changes from a liquid to a solid.", "It loses heat and changes from a solid to a liquid.", "It loses heat and changes from a liquid to a solid.", "It gains heat and changes from a solid to a gas."},
			answer:  "C",
			why:     "Away from the flame, the melted wax loses heat to the cooler surroundings and becomes solid.",
		},
	}},
}
