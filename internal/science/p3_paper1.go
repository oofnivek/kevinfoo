package science

// p3Paper1 is P3 Science Paper 1. Options are A to D in order.
var p3Paper1 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "Which one of these is a living thing?",
			Options: []string{"Toy robot", "Mushroom", "Cloud", "River"},
			answer:  "B",
			why:     "A mushroom is a fungus. It grows, reproduces and needs food, air and water.",
		},
		{
			Text:    "Which statement is true of all living things?",
			Options: []string{"They can walk.", "They have legs.", "They make their own food.", "They need air, food and water to stay alive."},
			answer:  "D",
			why:     "Plants cannot walk and animals cannot make their own food, but all of them need air, food and water.",
		},
		{
			Text:    "An animal has hair on its body and feeds its young with milk. Which group does it belong to?",
			Options: []string{"Mammals", "Birds", "Fish", "Reptiles"},
			answer:  "A",
			why:     "Mammals have hair or fur and feed their young with milk.",
		},
		{
			Text:    "An animal has six legs and three main body parts. Which group does it belong to?",
			Options: []string{"Fish", "Reptiles", "Insects", "Birds"},
			answer:  "C",
			why:     "Insects have six legs and three body parts: head, thorax and abdomen.",
		},
		{
			Text:    "Mould is growing on a slice of bread. Which statement about the mould is true?",
			Options: []string{"It is a non-living thing.", "It gets its food from the bread.", "It makes its own food.", "It is a flowering plant."},
			answer:  "B",
			why:     "Mould is a fungus. Fungi cannot make their own food, so the mould feeds on the bread.",
		},
		{
			Text:    "Which statement about bacteria is true?",
			Options: []string{"They are living things too small to see with our eyes alone.", "They are tiny insects.", "All of them are harmful.", "They are non-living things."},
			answer:  "A",
			why:     "Bacteria are living things seen only with a microscope. Some are useful, such as those used to make yoghurt.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "Which properties should the material for a raincoat have?",
			Options: []string{"Stiff and absorbent", "Stiff and waterproof", "Flexible and absorbent", "Flexible and waterproof"},
			answer:  "D",
			why:     "A raincoat must keep water out and bend easily as the wearer moves.",
		},
		{
			Text:    "Weights were hung on four strips of the same size until each strip broke. P broke at 4 kg, Q at 6 kg, R at 9 kg and S at 2 kg. Which strip is the strongest?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "C",
			why:     "R held the greatest weight before breaking, so it is the strongest.",
		},
		{
			Text:    "Mei wants to find out which type of cloth absorbs the most water. What should she keep the same for a fair test?",
			Options: []string{"Only the colour of the cloths", "The type of cloth", "The amount of water absorbed", "The size of the cloths and the time they are in the water"},
			answer:  "D",
			why:     "Only the type of cloth should change. The amount of water absorbed is what she measures.",
		},
		{
			Text:    "Which object will float on water?",
			Options: []string{"Wooden ice-cream stick", "Steel key", "Glass marble", "Metal spoon"},
			answer:  "A",
			why:     "The wooden stick floats. The key, marble and spoon sink.",
		},
		{
			Text:    "Why are the blades of scissors made of metal instead of rubber?",
			Options: []string{"Metal is flexible.", "Metal is hard and strong.", "Metal absorbs water.", "Metal is transparent."},
			answer:  "B",
			why:     "Blades must be hard and strong to keep a sharp edge and cut. Rubber is too soft.",
		},
		{
			Text:    "Which item is made from a material that comes from plants?",
			Options: []string{"Cotton shirt", "Woollen scarf", "Steel fork", "Glass bottle"},
			answer:  "A",
			why:     "Cotton comes from the cotton plant. Wool comes from animals such as sheep.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "What is the correct order of the stages in a butterfly's life cycle?",
			Options: []string{"Egg, pupa, larva, adult", "Egg, adult, larva, pupa", "Egg, larva, pupa, adult", "Egg, nymph, pupa, adult"},
			answer:  "C",
			why:     "The egg hatches into a larva (caterpillar), which becomes a pupa and then an adult.",
		},
		{
			Text:    "Which animal has a three-stage life cycle?",
			Options: []string{"Butterfly", "Mealworm beetle", "Mosquito", "Grasshopper"},
			answer:  "D",
			why:     "A grasshopper has the stages egg, nymph and adult. The others also have a pupa stage.",
		},
		{
			Text:    "Which statement about a newly hatched tadpole is true?",
			Options: []string{"It looks like an adult frog.", "It lives in water and has a tail.", "It lives on land.", "It has wings."},
			answer:  "B",
			why:     "A tadpole lives in water and uses its tail to swim. It looks different from the adult frog.",
		},
		{
			Text:    "What is the correct order of the stages in the life cycle of a flowering plant?",
			Options: []string{"Seed, young plant, adult plant", "Adult plant, young plant, seed", "Young plant, seed, adult plant", "Seed, adult plant, young plant"},
			answer:  "A",
			why:     "A seed grows into a young plant and then an adult plant, which produces new seeds.",
		},
		{
			Text:    "What do most seeds need in order to germinate?",
			Options: []string{"Light and soil only", "Water and soil only", "Air and light only", "Air, water and warmth"},
			answer:  "D",
			why:     "Seeds need air, water and warmth. Most can germinate without soil or light.",
		},
		{
			Text:    "What happens at the pupa stage of a butterfly?",
			Options: []string{"It lays eggs.", "It does not feed, and its body changes.", "It eats many leaves.", "It flies from flower to flower."},
			answer:  "B",
			why:     "The pupa does not feed. Inside the pupal case, its body changes into an adult butterfly.",
		},
		{
			Text:    "Which animal's young looks most like its adult?",
			Options: []string{"Butterfly", "Frog", "Cockroach", "Mosquito"},
			answer:  "C",
			why:     "A cockroach nymph looks like a small adult without wings. The other young look very different.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "Which object will be attracted by a magnet?",
			Options: []string{"Iron nail", "Rubber band", "Plastic ruler", "Wooden pencil"},
			answer:  "A",
			why:     "Iron is a magnetic material. Rubber, plastic and wood are not.",
		},
		{
			Text:    "Two bar magnets are brought close together. When will they repel each other?",
			Options: []string{"When a north pole faces a south pole", "When a south pole faces a north pole", "Always", "When a north pole faces a north pole"},
			answer:  "D",
			why:     "Like poles repel and unlike poles attract.",
		},
		{
			Text:    "A bar magnet is placed into a box of paper clips. Where will most of the clips stick?",
			Options: []string{"At the middle only", "At the north pole only", "At both ends", "Evenly along the magnet"},
			answer:  "C",
			why:     "The poles are at the two ends, where the pull of the magnet is strongest.",
		},
		{
			Text:    "A bar magnet hangs freely from a string, away from other magnets. How will it come to rest?",
			Options: []string{"Pointing up and down", "Pointing north and south", "Pointing east and west", "It will never stop turning"},
			answer:  "B",
			why:     "A freely hanging magnet rests in a north-south direction. A compass works this way.",
		},
		{
			Text:    "Which action can cause a magnet to lose its magnetism?",
			Options: []string{"Keeping it in a wooden drawer", "Wrapping it in paper", "Putting it in water for a few seconds", "Dropping it on the floor many times"},
			answer:  "D",
			why:     "Dropping, hammering or strongly heating a magnet can weaken it.",
		},
		{
			Text:    "One end of bar X is repelled by a magnet. What does this tell us about bar X?",
			Options: []string{"It is made of wood.", "It is not magnetic.", "It is a magnet.", "It is made of copper."},
			answer:  "C",
			why:     "Only two magnets can repel each other. A magnetic material that is not a magnet is only attracted.",
		},
	}},
}
