package science

// p3Paper4 is P3 Science Paper 4. Options are A to D in order.
var p3Paper4 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "Which of these can only some living things do?",
			Options: []string{"Grow", "Reproduce", "Fly", "Respond to changes"},
			answer:  "C",
			why:     "All living things grow, reproduce and respond to changes. Only some, such as most birds, can fly.",
		},
		{
			Text:    "A wooden chair was made from a tree. Why is the chair a non-living thing?",
			Options: []string{"It cannot grow or reproduce.", "It has four legs.", "It is hard.", "It is brown."},
			answer:  "A",
			why:     "The tree was living, but the chair cannot grow, reproduce or respond to changes.",
		},
		{
			Text:    "Which animal belongs to the same group as a frog?",
			Options: []string{"Lizard", "Turtle", "Goldfish", "Toad"},
			answer:  "D",
			why:     "Frogs and toads are amphibians. Lizards and turtles are reptiles, and a goldfish is a fish.",
		},
		{
			Text:    "Group 1 has an eagle, a duck and an ostrich. Group 2 has an ant, a beetle and a butterfly. How were the animals grouped?",
			Options: []string{"By whether they lay eggs", "By the number of legs they have", "By whether they live in water", "By whether they need food"},
			answer:  "B",
			why:     "The birds in Group 1 have two legs and the insects in Group 2 have six. All of them lay eggs and need food, and none of them lives under water.",
		},
		{
			Text:    "Why is a dolphin a mammal and not a fish?",
			Options: []string{"It lives in the sea.", "It has fins.", "It feeds its young with milk.", "It can swim fast."},
			answer:  "C",
			why:     "Mammals feed their young with milk. Fish also live in the sea, have fins and swim.",
		},
		{
			Text:    "A healthy green plant was watered every day but kept in a dark cupboard for a few weeks. It turned yellow and died. Why?",
			Options: []string{"It had no water.", "It could not make food without light.", "It had no air.", "It had too much food."},
			answer:  "B",
			why:     "Green plants need light to make food. The plant still had water and air.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "Why is wood, and not cloth, used to make the top of a table?",
			Options: []string{"Wood is stiff and strong.", "Wood is transparent.", "Wood is easy to fold.", "Wood absorbs water better."},
			answer:  "A",
			why:     "A table top must hold things up without bending. Cloth is too flexible.",
		},
		{
			Text:    "P is flexible and absorbs water. Q is flexible and waterproof. R is stiff and absorbs water. S is stiff and waterproof. Which material is best for a pail that must keep its shape when full of water?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "D",
			why:     "The pail must be stiff to keep its shape and waterproof to hold water.",
		},
		{
			Text:    "Ben hangs weights on strips to find out which material is the strongest. Which one thing should be different for each strip?",
			Options: []string{"The length", "The width", "The material", "The thickness"},
			answer:  "C",
			why:     "In a fair test, only the thing being tested should change. The strips should all be the same size.",
		},
		{
			Text:    "Why is frosted glass often used for bathroom windows?",
			Options: []string{"It lets in some light but we cannot see clearly through it.", "It does not let in any light.", "It absorbs water from the air.", "It is flexible and can be rolled up."},
			answer:  "A",
			why:     "Frosted glass is translucent. It lets in light and still gives privacy.",
		},
		{
			Text:    "Why is the outside of a bicycle helmet made of hard plastic and not cardboard?",
			Options: []string{"Hard plastic is easier to tear.", "Hard plastic is stronger and waterproof.", "Hard plastic absorbs water.", "Hard plastic is a metal."},
			answer:  "B",
			why:     "A helmet must protect the head and still work in the rain. Cardboard is weak, especially when it is wet.",
		},
		{
			Text:    "Material P can scratch Q. Material Q can scratch R. Which material is the softest?",
			Options: []string{"P", "Q", "R", "They are all equally hard."},
			answer:  "C",
			why:     "A harder material scratches a softer one. P is harder than Q, and Q is harder than R.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "A butterfly spent 5 days as an egg, 14 days as a larva and 10 days as a pupa. How many days after the egg was laid did the adult come out?",
			Options: []string{"15 days", "19 days", "24 days", "29 days"},
			answer:  "D",
			why:     "5 + 14 + 10 = 29 days. All three stages come before the adult.",
		},
		{
			Text:    "Why do many butterflies lay their eggs on leaves?",
			Options: []string{"The larvae can eat the leaves when they hatch.", "The eggs need to eat the leaves.", "The leaves turn into pupae.", "The adults eat the leaves."},
			answer:  "A",
			why:     "Caterpillars start eating soon after they hatch, so the leaves are food for them.",
		},
		{
			Text:    "What happens as a tadpole grows into an adult frog?",
			Options: []string{"It grows wings.", "It grows legs and loses its tail.", "It grows feathers.", "It becomes a pupa."},
			answer:  "B",
			why:     "The tadpole grows legs and its tail gets shorter until it is gone. Frogs do not have a pupa stage.",
		},
		{
			Text:    "Where are the seeds of a papaya plant found?",
			Options: []string{"Inside the stem", "On the roots", "On the leaves", "Inside the fruit"},
			answer:  "D",
			why:     "The fruit holds the seeds, which can grow into new papaya plants.",
		},
		{
			Text:    "Which of these animals gives birth to its young alive instead of laying eggs?",
			Options: []string{"Cat", "Duck", "Frog", "Crocodile"},
			answer:  "A",
			why:     "Cats, like most mammals, give birth to their young alive. Ducks, frogs and crocodiles lay eggs.",
		},
		{
			Text:    "A young cockroach sheds its hard outer covering several times. Why?",
			Options: []string{"It is getting ready to lay eggs.", "It is turning into a pupa.", "The covering cannot stretch as it grows.", "It is too warm."},
			answer:  "C",
			why:     "The hard covering does not grow with the body, so the nymph sheds it to grow bigger. This is called moulting.",
		},
		{
			Text:    "Mia put seeds on wet cotton wool in a bright box and in a dark box. Both boxes were equally warm. The seeds in both boxes germinated. What does this show?",
			Options: []string{"The seeds do not need water to germinate.", "The seeds do not need light to germinate.", "The seeds do not need air to germinate.", "The seeds do not need warmth to germinate."},
			answer:  "B",
			why:     "The seeds in the dark box germinated too. Both boxes had water, air and warmth, so the test tells us nothing about those.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "A horseshoe magnet is shaped like the letter U. Which poles does it have?",
			Options: []string{"Only a north pole", "Only a south pole", "One north pole and one south pole", "No poles"},
			answer:  "C",
			why:     "Every magnet has a north pole and a south pole, whatever its shape.",
		},
		{
			Text:    "A recycling centre moves a strong magnet over a pile of rubbish. Which items will the magnet pick up?",
			Options: []string{"Aluminium cans", "Glass bottles", "Plastic bottles", "Steel cans"},
			answer:  "D",
			why:     "Steel is a magnetic material. Aluminium, glass and plastic are not.",
		},
		{
			Text:    "Both ends of rod Y are attracted by the north pole of a magnet. What is rod Y?",
			Options: []string{"A magnet", "A magnetic material that is not a magnet", "A piece of wood", "A piece of copper"},
			answer:  "B",
			why:     "If rod Y were a magnet, one of its ends would be repelled. Wood and copper would not be attracted.",
		},
		{
			Text:    "A steel paper clip is at the bottom of a glass of water. How can you take it out without wetting your hands or pouring out the water?",
			Options: []string{"Slide a magnet up the outside of the glass.", "Slide a wooden ruler up the outside of the glass.", "Blow on the water.", "Shine a torch on the clip."},
			answer:  "A",
			why:     "Magnetism passes through glass and water, so the magnet can pull the clip up the side.",
		},
		{
			Text:    "A nail was stroked with a magnet. After 10 strokes it picked up 2 pins, after 20 strokes 4 pins and after 30 strokes 6 pins. What does this show?",
			Options: []string{"More strokes made the nail a weaker magnet.", "The number of strokes made no difference.", "The nail was made of plastic.", "More strokes made the nail a stronger magnet."},
			answer:  "D",
			why:     "The nail picked up more pins after more strokes, so it had become a stronger magnet.",
		},
		{
			Text:    "Two toy train carriages each have a north pole at one end and a south pole at the other. When they are brought together, they push each other away. How can they be made to join?",
			Options: []string{"Turn one carriage around.", "Turn both carriages around.", "Push them together more slowly.", "Paint both carriages the same colour."},
			answer:  "A",
			why:     "Like poles are facing each other. Turning one carriage makes unlike poles face each other, so they attract. Turning both would leave like poles facing.",
		},
	}},
}
