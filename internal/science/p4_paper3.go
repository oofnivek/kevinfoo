package science

// p4Paper3 is P4 Science Paper 3. Options are A to D in order.
var p4Paper3 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "A flower stem is cut from a plant and left on a dry table. After some hours, its leaves droop. Why?",
			Options: []string{"The leaves are getting too much water.", "The leaves no longer get water from the roots.", "The stem has grown new roots.", "The leaves have too much food."},
			answer:  "B",
			why:     "The cut stem is no longer joined to the roots, so no new water reaches the leaves.",
		},
		{
			Text:    "Some plants have weak stems that climb up trees or poles. How does climbing help these plants?",
			Options: []string{"Their roots no longer need water.", "Their stems no longer need water.", "Their leaves can hold on to the soil.", "Their leaves can reach more light."},
			answer:  "D",
			why:     "A weak stem cannot stand upright by itself. By climbing, the plant lifts its leaves to where there is more light.",
		},
		{
			Text:    "Which plant part is correctly matched with its job?",
			Options: []string{"Leaf: makes food", "Stem: takes in water from the soil", "Root: makes food using light", "Leaf: holds the plant firmly in the soil"},
			answer:  "A",
			why:     "Leaves make food. Roots take in water and hold the plant firmly in the soil.",
		},
		{
			Text:    "A white stalk of celery stands in blue water. The blue colour rises 2 cm in 10 minutes, 4 cm in 20 minutes and 6 cm in 30 minutes. If it keeps rising in the same way, how high will it be after 40 minutes?",
			Options: []string{"4 cm", "6 cm", "8 cm", "10 cm"},
			answer:  "C",
			why:     "The colour rises 2 cm every 10 minutes. 6 cm + 2 cm = 8 cm.",
		},
		{
			Text:    "Which statement about the leaves, stem and roots of a plant is true?",
			Options: []string{"They all do exactly the same job.", "Only the leaves are useful to the plant.", "The stem does not have a job.", "They do different jobs that help the plant stay alive."},
			answer:  "D",
			why:     "The parts work together as a system. Each part has its own jobs, and the plant needs all of them.",
		},
	}},
	{Name: "Human body systems", Questions: []Question{
		{
			Text:    "Which body system supports the body, gives it its shape and protects organs such as the brain?",
			Options: []string{"Digestive system", "Circulatory system", "Skeletal system", "Respiratory system"},
			answer:  "C",
			why:     "The skeletal system is made up of bones. For example, the skull protects the brain.",
		},
		{
			Text:    "Undigested food leaves the body through the anus. Which of these parts does it pass through just before that?",
			Options: []string{"Large intestine", "Stomach", "Gullet", "Small intestine"},
			answer:  "A",
			why:     "The large intestine comes after the small intestine and is the last of these four parts.",
		},
		{
			Text:    "In which part of the digestive system is the digestion of food completed?",
			Options: []string{"Stomach", "Small intestine", "Large intestine", "Gullet"},
			answer:  "B",
			why:     "Digestion starts in the mouth, continues in the stomach and is completed in the small intestine.",
		},
		{
			Text:    "When Jia runs, she breathes faster and her heart beats faster. Which two systems are working harder to bring oxygen to her muscles?",
			Options: []string{"Digestive and skeletal systems", "Digestive and respiratory systems", "Skeletal and circulatory systems", "Respiratory and circulatory systems"},
			answer:  "D",
			why:     "The respiratory system takes in the oxygen. The circulatory system carries it in the blood to the muscles.",
		},
		{
			Text:    "Dan is ill, and his large intestine is not absorbing enough water. What will his waste be like?",
			Options: []string{"It will be very dry and hard.", "It will be watery.", "It will have no undigested food in it.", "It will turn back into fresh food."},
			answer:  "B",
			why:     "The water that is not absorbed stays in the waste, so the waste is watery.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "Which statement is true of a stone, some oil and some air?",
			Options: []string{"They all have mass and take up space.", "They all have a fixed shape.", "They all have a fixed volume.", "They can all be compressed easily."},
			answer:  "A",
			why:     "All three are matter. Only the stone has a fixed shape, and only air can be compressed easily.",
		},
		{
			Text:    "A syringe is completely filled with water and its opening is sealed. The plunger cannot be pushed in. What does this show about water?",
			Options: []string{"It has no mass.", "It has a fixed shape.", "It cannot be compressed easily.", "It does not take up space."},
			answer:  "C",
			why:     "Water has a fixed volume, so it cannot be squeezed into a smaller space by hand.",
		},
		{
			Text:    "A funnel is fixed in the mouth of an empty bottle, and clay seals the gap around it. When water is poured in quickly, most of it stays in the funnel. What will help the water to flow into the bottle?",
			Options: []string{"Adding more clay", "Pouring more water into the funnel", "Covering the funnel with a lid", "Making a hole in the clay"},
			answer:  "D",
			why:     "Air in the bottle takes up space. A hole lets the air out, so the water can flow in.",
		},
		{
			Text:    "A ball of clay has a mass of 80 g. It is pressed flat, and no clay is added or removed. What is its mass now?",
			Options: []string{"Less than 80 g", "80 g", "More than 80 g", "0 g"},
			answer:  "B",
			why:     "Only the shape has changed. The amount of clay is the same, so its mass is the same.",
		},
		{
			Text:    "Sand can be poured and takes the shape of its cup. Why is a grain of sand still a solid?",
			Options: []string{"Each grain has its own fixed shape.", "Each grain has no mass.", "Each grain changes its shape to fit the cup.", "Each grain has no fixed volume."},
			answer:  "A",
			why:     "The grains move past each other, but each grain keeps its own shape and volume.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "Early one morning, the Sun is low in the east. On which side of a tree will its shadow be?",
			Options: []string{"North", "South", "East", "West"},
			answer:  "D",
			why:     "A shadow forms on the side away from the light. The Sun is in the east, so the shadow is in the west.",
		},
		{
			Text:    "A toy is between a torch and a wall. Only the torch is moved, and it is moved further away from the toy. What happens to the shadow on the wall?",
			Options: []string{"It becomes bigger.", "It becomes smaller.", "It stays the same size.", "It changes into the shape of the torch."},
			answer:  "B",
			why:     "When the torch is further away, the toy blocks a smaller part of the light, so the shadow is smaller.",
		},
		{
			Text:    "A tin can makes a round shadow when a torch shines at its end. It makes a rectangular shadow when the torch shines at its side. What does this show?",
			Options: []string{"Every shadow is round.", "The can changes its shape.", "The way an object is turned can change the shape of its shadow.", "Light passes through the can."},
			answer:  "C",
			why:     "The shadow has the outline of the side facing the light. When the can is turned, the outline changes.",
		},
		{
			Text:    "Why do some shops put stickers on their clear glass doors?",
			Options: []string{"Clear glass blocks all light, so people cannot see the shop.", "Clear glass gives out bright light that hurts our eyes.", "Clear glass lets most light through, so people may not notice the door.", "Clear glass makes very dark shadows on the floor."},
			answer:  "C",
			why:     "We see through clear glass easily, so we may walk into it. The stickers are easier to see.",
		},
		{
			Text:    "Two torches shine at a pole from different directions. The pole's shadows fall on a wide white wall behind it. How many shadows can be seen on the wall?",
			Options: []string{"Two, because the pole blocks light from each torch", "One, because there is only one pole", "None, because two torches cannot make a shadow", "Four, because each torch makes two shadows"},
			answer:  "A",
			why:     "Each torch makes its own shadow of the pole. They fall in different places because the light comes from different directions.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "When a thermometer with liquid inside is put into hot water, the liquid in the tube rises. Why?",
			Options: []string{"The liquid loses heat and contracts.", "The liquid gains heat and expands.", "Hot water enters the tube.", "The liquid becomes a solid."},
			answer:  "B",
			why:     "Liquids expand when they gain heat, so the liquid takes up more space and moves up the tube.",
		},
		{
			Text:    "A metal block at 80°C is put into a cup of water at 30°C. Which of these could be the temperature of both when they become equally hot?",
			Options: []string{"100°C", "90°C", "80°C", "50°C"},
			answer:  "D",
			why:     "The block loses heat and the water gains heat. Their final temperature must be between 30°C and 80°C.",
		},
		{
			Text:    "How does a thick woollen sweater keep us warm in a cold place?",
			Options: []string{"It traps air, which slows down heat loss from our body.", "It makes its own heat.", "It lets heat leave our body faster.", "It absorbs cold from our body."},
			answer:  "A",
			why:     "Air is a poor conductor of heat. The sweater does not make heat. It helps us lose our own heat more slowly.",
		},
		{
			Text:    "A bar of chocolate was left in a hot car and became runny. What happened to it?",
			Options: []string{"It lost heat and changed from a solid to a liquid.", "It gained heat and changed from a liquid to a solid.", "It gained heat and changed from a solid to a liquid.", "It gained heat and changed from a solid to a gas."},
			answer:  "C",
			why:     "The chocolate gained heat from the hot air in the car and melted.",
		},
		{
			Text:    "A metal ball can just pass through a metal ring. After only the ball is heated, it cannot pass through. What should be done so that the ball can pass through again?",
			Options: []string{"Heat the ball more.", "Cool the ring with ice.", "Paint the ball.", "Let the ball cool down."},
			answer:  "D",
			why:     "The ball expanded when it was heated. When it cools, it contracts to its old size. Cooling the ring would make the ring smaller.",
		},
	}},
}
