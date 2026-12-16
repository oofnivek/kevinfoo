package science

// p3Paper3 is P3 Science Paper 3. Options are A to D in order.
var p3Paper3 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "A potted plant was placed beside a window. After a week, its stem had bent towards the light. What does this show about living things?",
			Options: []string{"They reproduce.", "They respond to changes around them.", "They all need soil.", "They can move from place to place."},
			answer:  "B",
			why:     "The plant responded to the light by bending towards it. It did not move to a new place.",
		},
		{
			Text:    "Which of these animals is a reptile?",
			Options: []string{"Frog", "Goldfish", "Duck", "Turtle"},
			answer:  "D",
			why:     "A turtle has dry, scaly skin and lays eggs on land. A frog is an amphibian, a goldfish is a fish and a duck is a bird.",
		},
		{
			Text:    "Why is a spider not an insect?",
			Options: []string{"It has eight legs.", "It cannot fly.", "It eats other animals.", "It lays eggs."},
			answer:  "A",
			why:     "Insects have six legs. Some insects also cannot fly, eat other animals and lay eggs.",
		},
		{
			Text:    "Which two living things both reproduce from spores?",
			Options: []string{"Rose and fern", "Mushroom and orchid", "Fern and mushroom", "Hibiscus and rose"},
			answer:  "C",
			why:     "Ferns and mushrooms produce spores. Roses, orchids and hibiscus are flowering plants, which grow from seeds.",
		},
		{
			Text:    "Which of these animals breathes through gills?",
			Options: []string{"Goldfish", "Whale", "Turtle", "Penguin"},
			answer:  "A",
			why:     "Fish breathe through gills. Whales, turtles and penguins breathe air with lungs, even though they swim.",
		},
		{
			Text:    "Which fungus is used to make bread dough rise?",
			Options: []string{"Mould", "Yeast", "Toadstool", "Bracket fungus"},
			answer:  "B",
			why:     "Yeast gives off gas in the dough, which makes the dough rise.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "Which properties make glass suitable for the sides of a fish tank?",
			Options: []string{"Flexible and waterproof", "Transparent and absorbent", "Flexible and absorbent", "Transparent and waterproof"},
			answer:  "D",
			why:     "We can see the fish through the glass, and the water stays inside. Glass is not flexible or absorbent.",
		},
		{
			Text:    "The same weight was hung on the end of four rods of the same size. P bent by 2 cm, Q by 9 cm, R by 12 cm and S by 5 cm. Which rod is the most flexible?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "C",
			why:     "R bent the most under the same weight, so it is the most flexible.",
		},
		{
			Text:    "Why are cups for small children often made of plastic instead of glass?",
			Options: []string{"Plastic absorbs water.", "Plastic does not break easily when dropped.", "Plastic is always transparent.", "Plastic is harder than glass."},
			answer:  "B",
			why:     "Glass can break into sharp pieces when it is dropped. A plastic cup is safer.",
		},
		{
			Text:    "In which group do all the objects sink in water?",
			Options: []string{"Cork, coin, dry leaf", "Ice cube, stone, ping-pong ball", "Candle, iron nail, feather", "Coin, glass marble, steel key"},
			answer:  "D",
			why:     "The coin, marble and key all sink. Each of the other groups has objects that float, such as the cork, ice cube and candle.",
		},
		{
			Text:    "Why is rubber, and not glass, used to make bicycle tyres?",
			Options: []string{"Rubber is strong and flexible.", "Rubber is transparent.", "Rubber absorbs water well.", "Rubber is stiff and breaks easily."},
			answer:  "A",
			why:     "A tyre must bend a little over bumps without breaking. Glass would crack.",
		},
		{
			Text:    "Which of these is a material and not an object?",
			Options: []string{"Chair", "Bottle", "Wood", "Spoon"},
			answer:  "C",
			why:     "A material is what objects are made of. Wood can be used to make objects such as chairs and spoons.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "How can you tell that a flowering plant has become an adult plant?",
			Options: []string{"It can produce flowers and seeds.", "Its first root has just grown.", "Its first leaf has just opened.", "It has just come out of the soil."},
			answer:  "A",
			why:     "An adult plant can reproduce, so it can produce flowers and seeds. The other choices describe a very young plant.",
		},
		{
			Text:    "How is a caterpillar different from an adult butterfly?",
			Options: []string{"The caterpillar lays eggs.", "The caterpillar lives in water.", "The caterpillar does not need food.", "The caterpillar has no wings."},
			answer:  "D",
			why:     "Only the adult butterfly has wings and can lay eggs. The caterpillar lives on plants and eats leaves.",
		},
		{
			Text:    "At which stage of its life cycle can a female mosquito lay eggs?",
			Options: []string{"Egg", "Adult", "Larva", "Pupa"},
			answer:  "B",
			why:     "Only adults can reproduce. The larva and pupa must become adults first.",
		},
		{
			Text:    "A plant was 3 cm tall on Day 4, 7 cm tall on Day 6 and 12 cm tall on Day 8. How much taller did it grow from Day 4 to Day 8?",
			Options: []string{"4 cm", "5 cm", "9 cm", "12 cm"},
			answer:  "C",
			why:     "12 cm - 3 cm = 9 cm.",
		},
		{
			Text:    "Why is it important for living things to reproduce?",
			Options: []string{"So that they can live forever", "So that they do not need food", "So that their kind does not die out", "So that they can grow taller"},
			answer:  "C",
			why:     "All living things die one day. Having young keeps their kind going.",
		},
		{
			Text:    "Raj put bean seeds on wet cotton wool in two dishes. He kept one dish in a cold refrigerator and the other in a warm cupboard. Both places were dark. Only the seeds in the cupboard germinated. What does this show?",
			Options: []string{"The seeds need light to germinate.", "The seeds need warmth to germinate.", "The seeds need soil to germinate.", "The seeds need cold air to germinate."},
			answer:  "B",
			why:     "Both dishes were wet and in the dark. The only difference was that the cupboard was warm.",
		},
		{
			Text:    "What is the young of a grasshopper called?",
			Options: []string{"Nymph", "Pupa", "Tadpole", "Caterpillar"},
			answer:  "A",
			why:     "A grasshopper's egg hatches into a nymph. A tadpole is a young frog and a caterpillar is a young butterfly or moth.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "The north pole of a magnet attracts end Y of another magnet. What is end Y?",
			Options: []string{"A north pole", "Both a north pole and a south pole", "Neither a north pole nor a south pole", "A south pole"},
			answer:  "D",
			why:     "Unlike poles attract, so end Y must be a south pole.",
		},
		{
			Text:    "Which of these metals is attracted by a magnet?",
			Options: []string{"Copper", "Nickel", "Aluminium", "Gold"},
			answer:  "B",
			why:     "Nickel is a magnetic material, like iron and steel. Copper, aluminium and gold are not.",
		},
		{
			Text:    "Why does a compass needle always come to rest pointing north and south?",
			Options: []string{"The needle is made of plastic.", "The needle is pushed by the wind.", "The needle is a magnet.", "The needle is very heavy."},
			answer:  "C",
			why:     "A magnet that can turn freely comes to rest in the north-south direction.",
		},
		{
			Text:    "Four magnets were moved slowly towards identical paper clips. P attracted a clip from 2 cm away, Q from 4 cm, R from 3 cm and S from 6 cm. Which magnet is the strongest?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "D",
			why:     "S attracted the clip from the greatest distance, so it is the strongest.",
		},
		{
			Text:    "A magnet attracts a paper clip through one sheet of cardboard. More and more sheets are added between them. What happens to the pull on the clip?",
			Options: []string{"It becomes weaker.", "It becomes stronger.", "It stays the same.", "It changes into a push."},
			answer:  "A",
			why:     "More sheets move the clip further from the magnet, so the pull becomes weaker.",
		},
		{
			Text:    "Wire is coiled around an iron nail. When the wire is connected to a battery, the nail attracts paper clips. What has the nail become?",
			Options: []string{"A compass", "An electromagnet", "A battery", "A ring magnet"},
			answer:  "B",
			why:     "Electricity flowing through the coil turns the nail into a magnet. This is called an electromagnet.",
		},
	}},
}
