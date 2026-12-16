package science

// p4Paper2 is P4 Science Paper 2. Options are A to D in order.
var p4Paper2 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "After a storm, plant X had been blown over but plant Y was still upright. Both plants are the same height. What is the most likely reason?",
			Options: []string{"Y has roots that spread wider and deeper.", "Y has more flowers.", "Y has greener leaves.", "Y has fewer roots."},
			answer:  "A",
			why:     "Roots hold a plant firmly in the soil. Wide, deep roots hold it better.",
		},
		{
			Text:    "How does an upright stem help the leaves of a plant?",
			Options: []string{"It takes in water from the soil for them.", "It keeps them in the dark.", "It holds them up to get light.", "It stops them from making food."},
			answer:  "C",
			why:     "The stem supports the leaves and holds them up, so they can get the light they need to make food.",
		},
		{
			Text:    "The leaves of a cactus are thin spines, but its thick stem is green. Which job of most leaves does the green stem do for the cactus?",
			Options: []string{"Taking in water from the soil", "Holding the plant in the soil", "Making seeds", "Making food"},
			answer:  "D",
			why:     "In most plants, the green leaves make food. In a cactus, the green stem does this job.",
		},
		{
			Text:    "Ravi wants to find out if the number of leaves affects how tall a plant grows. He uses two similar plants and removes half the leaves from one. What else should he do to make the test fair?",
			Options: []string{"Water only the plant with more leaves.", "Give both plants the same amount of water and light.", "Put one plant in the dark.", "Plant them in different types of soil."},
			answer:  "B",
			why:     "Only the number of leaves should be different. Everything else must be kept the same.",
		},
		{
			Text:    "A carrot is a thick, swollen root. What does the carrot plant store in it?",
			Options: []string{"Light", "Seeds", "Food", "Soil"},
			answer:  "C",
			why:     "The leaves make food for the plant. The carrot plant stores the extra food in its thick root.",
		},
	}},
	{Name: "Human body systems", Questions: []Question{
		{
			Text:    "Which body system takes in oxygen from the air?",
			Options: []string{"Digestive system", "Respiratory system", "Skeletal system", "Muscular system"},
			answer:  "B",
			why:     "We breathe using the respiratory system. It takes in oxygen and removes carbon dioxide.",
		},
		{
			Text:    "What is the main job of the circulatory system?",
			Options: []string{"To break down food", "To give the body its shape", "To take in air", "To carry blood around the body"},
			answer:  "D",
			why:     "The heart pumps blood around the body. The blood carries food and oxygen to all the parts.",
		},
		{
			Text:    "What happens to food in the stomach?",
			Options: []string{"It is mixed with digestive juices and broken down further.", "It is chewed into small pieces.", "It is mixed with saliva for the first time.", "It leaves the body as waste."},
			answer:  "A",
			why:     "The stomach has digestive juices that break food down further. Chewing and mixing with saliva happen in the mouth.",
		},
		{
			Text:    "What is the job of the gullet?",
			Options: []string{"To absorb water from undigested food", "To pass digested food into the blood", "To move food from the mouth to the stomach", "To store waste"},
			answer:  "C",
			why:     "The gullet is a tube that pushes swallowed food down to the stomach.",
		},
		{
			Text:    "Why must the food we eat be digested?",
			Options: []string{"So that it becomes simple substances that the body can use", "So that it can stay in the stomach forever", "So that it becomes larger pieces", "So that all of it leaves the body as waste"},
			answer:  "A",
			why:     "Food must be broken down into simple substances before it can pass into the blood and be used.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "Which of these has no fixed shape and no fixed volume?",
			Options: []string{"Milk in a cup", "A sugar cube", "A glass marble", "Air in a balloon"},
			answer:  "D",
			why:     "Air is a gas. Milk is a liquid, which has a fixed volume. The sugar cube and the marble are solids.",
		},
		{
			Text:    "A steel tank has a volume of 200 cm³ and is full of air. Another 50 cm³ of air is pumped into it. What is the volume of the air in the tank now?",
			Options: []string{"150 cm³", "200 cm³", "250 cm³", "300 cm³"},
			answer:  "B",
			why:     "Air can be compressed and always fills its container. The tank's volume is 200 cm³, so the volume of the air is also 200 cm³.",
		},
		{
			Text:    "A flat balloon has a mass of 2.0 g. After a lot of air is pumped into it, its mass is 2.1 g. What does this show?",
			Options: []string{"Air has a fixed shape.", "Air has a fixed volume.", "Air has mass.", "Air does not take up space."},
			answer:  "C",
			why:     "The only thing added was air, so the extra 0.1 g came from the air.",
		},
		{
			Text:    "What should Mei use to measure the mass of an apple?",
			Options: []string{"Electronic balance", "Measuring cylinder", "Thermometer", "Ruler"},
			answer:  "A",
			why:     "A balance measures mass. A measuring cylinder measures volume, and a thermometer measures temperature.",
		},
		{
			Text:    "A dry tissue is stuck inside the bottom of a glass. The glass is turned upside down and pushed straight down into water. The tissue stays dry. Why?",
			Options: []string{"The tissue is waterproof.", "The glass absorbs the water.", "The water has no mass.", "The air in the glass takes up space and keeps the water away."},
			answer:  "D",
			why:     "Air is trapped in the glass. Because air takes up space, the water cannot reach the tissue.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "Tom can see a candle flame through a straight tube. When the tube is bent, he cannot see the flame through it. Why?",
			Options: []string{"The flame stops giving out light.", "Light travels in straight lines.", "Light can bend around corners.", "The tube becomes a source of light."},
			answer:  "B",
			why:     "Light from the flame cannot follow the bend, so it does not reach his eye.",
		},
		{
			Text:    "A torch shines straight at a ball in front of a wall. What is the shape of the shadow on the wall?",
			Options: []string{"Square", "Triangle", "Circle", "Star"},
			answer:  "C",
			why:     "The ball blocks light in the shape of its outline, which is a circle.",
		},
		{
			Text:    "A toy is between a torch and a screen. Only the screen is moved, and it is moved further away from the toy. What happens to the shadow on the screen?",
			Options: []string{"It becomes smaller.", "It stays the same size.", "It becomes brighter than the rest of the screen.", "It becomes bigger."},
			answer:  "D",
			why:     "The light spreads out from the torch, so the dark area behind the toy gets wider further away.",
		},
		{
			Text:    "Why can we not see anything in a completely dark room?",
			Options: []string{"There is no light to enter our eyes.", "Our eyes stop giving out light.", "The objects in the room disappear.", "The objects reflect too much light."},
			answer:  "A",
			why:     "We see an object only when light from it enters our eyes. With no light, there is nothing to reflect.",
		},
		{
			Text:    "Why can we see ourselves clearly in a mirror?",
			Options: []string{"It gives out its own light.", "It has a smooth, shiny surface that reflects light well.", "It lets all the light pass through.", "It absorbs all the light."},
			answer:  "B",
			why:     "The mirror reflects light from us back into our eyes. It is not a source of light.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "What does the temperature of an object tell us?",
			Options: []string{"How heavy the object is", "How much space the object takes up", "How hot the object is", "How big the object is"},
			answer:  "C",
			why:     "Temperature is a measurement of how hot something is. We measure it in degrees Celsius (°C).",
		},
		{
			Text:    "Which of these is a natural source of heat?",
			Options: []string{"The Sun", "An electric iron", "A hair dryer", "A toaster"},
			answer:  "A",
			why:     "The Sun gives out heat naturally. The others are made by people and need electricity.",
		},
		{
			Text:    "Why are small gaps left between the rails of some railway tracks?",
			Options: []string{"To let the rails melt on hot days", "To make the rails lighter", "To keep the rails cold", "To give the rails room to expand on hot days"},
			answer:  "D",
			why:     "Metal expands when it gains heat. Without gaps, the rails could push against each other and bend.",
		},
		{
			Text:    "A pot of water at 25°C is put on a hot stove for one minute. What happens to the temperature of the water?",
			Options: []string{"It falls, because the water gains heat.", "It rises, because the water gains heat.", "It rises, because the water loses heat.", "It stays the same, because water cannot gain heat."},
			answer:  "B",
			why:     "Heat moves from the hot stove to the cooler water. When the water gains heat, its temperature rises.",
		},
		{
			Text:    "Four spoons of the same size are placed in hot soup. The spoons are made of different materials. Which spoon's handle will become hot first?",
			Options: []string{"Steel spoon", "Wooden spoon", "Plastic spoon", "Rubber spoon"},
			answer:  "A",
			why:     "Steel is a metal, and metals are good conductors of heat. Wood, plastic and rubber are poor conductors.",
		},
	}},
}
