package science

// p3Paper8 is P3 Science Paper 8. Options are A to D in order.
var p3Paper8 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "An ant has 6 legs and a sparrow has 2 legs. How many legs do 3 ants and 2 sparrows have altogether?",
			Options: []string{"8", "18", "22", "30"},
			answer:  "C",
			why:     "3 ants have 18 legs and 2 sparrows have 4 legs. 18 + 4 = 22.",
		},
		{
			Text:    "How are a moss and a rose plant alike?",
			Options: []string{"They have flowers.", "They are fungi.", "They grow from seeds.", "They can make their own food."},
			answer:  "D",
			why:     "Both are green plants that make food using light. A moss does not have flowers or seeds.",
		},
		{
			Text:    "A mango tree has no flowers this month. Is it still a flowering plant?",
			Options: []string{"Yes, because it can produce flowers at some time.", "No, because it has no flowers now.", "No, because it has leaves.", "Yes, because all plants have flowers."},
			answer:  "A",
			why:     "Flowering plants do not have flowers all the time. Plants such as ferns never have flowers.",
		},
		{
			Text:    "Raj asks questions about an animal. Does it have feathers? No. Does it have hair or fur? No. Does it have six legs? Yes. Which animal could it be?",
			Options: []string{"Parrot", "Beetle", "Mouse", "Snake"},
			answer:  "B",
			why:     "An animal with six legs is an insect, and a beetle is an insect.",
		},
		{
			Text:    "A chick had a mass of 40 g when it hatched, 120 g after 2 weeks and 300 g after 4 weeks. Which characteristic of living things does this show?",
			Options: []string{"Living things reproduce.", "Living things grow.", "Living things respond to changes.", "Living things die."},
			answer:  "B",
			why:     "The mass of the chick increased because it was growing.",
		},
		{
			Text:    "A tree stays in the same place all its life. Why is it still a living thing?",
			Options: []string{"It is tall.", "It is made of a hard material.", "It grows and reproduces.", "It gives us shade."},
			answer:  "C",
			why:     "Living things do not have to move from place to place. A tree needs air, food and water, grows and reproduces.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "Why are the flippers used by swimmers made of a flexible material?",
			Options: []string{"They sink to the bottom of the pool.", "They absorb a lot of water.", "They let light pass through.", "They bend as the swimmer kicks."},
			answer:  "D",
			why:     "Flippers bend and push against the water without breaking.",
		},
		{
			Text:    "A paper straw becomes soft after it has been in a drink for a long time. Why?",
			Options: []string{"Paper is waterproof.", "Paper absorbs water.", "Paper is a metal.", "Paper is stronger when it is wet."},
			answer:  "B",
			why:     "The paper soaks up some of the drink and becomes weaker.",
		},
		{
			Text:    "A large log floats on a lake, but a small pebble sinks. What does this show?",
			Options: []string{"All large objects float.", "All small objects float.", "Wood always sinks in water.", "We cannot tell if an object floats just by its size."},
			answer:  "D",
			why:     "The log is much bigger than the pebble, but it still floats.",
		},
		{
			Text:    "Why is clear plastic a suitable material for the roof of a plant house?",
			Options: []string{"It lets in light and keeps out rain.", "It keeps out light and lets in rain.", "It absorbs rain and gives it to the plants.", "It is heavy and keeps the plants dark."},
			answer:  "A",
			why:     "The plants need light, and the waterproof roof protects them from heavy rain.",
		},
		{
			Text:    "Material X is strong and stiff. Which object would it be the most suitable for?",
			Options: []string{"A pair of socks", "A shelf for heavy books", "A skipping rope", "A bath towel"},
			answer:  "B",
			why:     "A shelf must not bend or break under a heavy load. Socks, ropes and towels must be flexible.",
		},
		{
			Text:    "Mei pours the same amount of water onto different materials stretched over identical cups. She wants to know which is the most waterproof. What should she measure?",
			Options: []string{"The amount of water in each cup after the same time", "The colour of each material", "The size of each cup", "The price of each material"},
			answer:  "A",
			why:     "The less water that passes through and collects in the cup, the more waterproof the material is.",
		},
		{
			Text:    "What is one disadvantage of using ceramic to make plates?",
			Options: []string{"Ceramic soaks up soup.", "Ceramic bends when food is put on it.", "Ceramic melts in warm water.", "Ceramic breaks easily when it is dropped."},
			answer:  "D",
			why:     "Ceramic is hard and waterproof, but it can break when it hits the floor.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "A hen's eggs take 21 days to hatch. If the hen starts sitting on them on 1 June, on which date should they hatch?",
			Options: []string{"12 June", "21 June", "22 June", "30 June"},
			answer:  "C",
			why:     "21 days after 1 June is 22 June.",
		},
		{
			Text:    "These are the stages in a mosquito's life. P: a larva wriggles in water. Q: an adult flies away. R: eggs are laid on water. S: a pupa floats near the surface. What is the correct order?",
			Options: []string{"R, P, S, Q", "R, S, P, Q", "P, R, S, Q", "Q, S, P, R"},
			answer:  "A",
			why:     "The order is egg, larva, pupa and adult.",
		},
		{
			Text:    "Ella finds some small creatures that look like worms in old flour. Later, they become pupae and then beetles. What were they?",
			Options: []string{"Earthworms", "Beetle eggs", "Beetle larvae", "Young cockroaches"},
			answer:  "C",
			why:     "The larva of a beetle looks like a worm. It becomes a pupa before it becomes an adult beetle.",
		},
		{
			Text:    "Two bean plants are growing in the same classroom. What is the best way to compare how they grow?",
			Options: []string{"Measure the height of both plants on the same days", "Measure one plant in the first week and the other a month later", "Look only at the taller plant", "Guess the height of each plant"},
			answer:  "A",
			why:     "Measuring both on the same days makes the results fair to compare.",
		},
		{
			Text:    "A cockroach's egg case had 30 eggs. Only 24 of the eggs hatched, and 6 of the nymphs died before they became adults. How many became adults?",
			Options: []string{"18", "24", "30", "36"},
			answer:  "A",
			why:     "24 nymphs hatched and 6 died. 24 - 6 = 18.",
		},
		{
			Text:    "A class has raised some butterflies from caterpillars found in the school garden. What is the most caring thing to do with the adult butterflies?",
			Options: []string{"Keep them in a small jar without food", "Release them in the garden", "Throw them away", "Put them in the refrigerator"},
			answer:  "B",
			why:     "In the garden, the butterflies can find food and lay eggs, so the life cycle can continue.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "Bar magnets 1 and 2 are close together. The north pole of magnet 1 repels end P of magnet 2. End P then attracts end Q of magnet 3. What is end Q?",
			Options: []string{"A north pole", "Both a north pole and a south pole", "Not a pole", "A south pole"},
			answer:  "D",
			why:     "End P is repelled by a north pole, so it is a north pole. It attracts end Q of a magnet, so Q is a south pole.",
		},
		{
			Text:    "Why does a fridge magnet fall off when it is placed on a wooden door?",
			Options: []string{"Wood repels all magnets.", "Wood is too heavy.", "Wood makes the magnet melt.", "Wood is not a magnetic material."},
			answer:  "D",
			why:     "Magnets attract magnetic materials such as iron and steel. They do not attract wood.",
		},
		{
			Text:    "An electromagnet picks up 4 paper clips with 1 battery and 8 paper clips with 2 batteries. If this pattern goes on, how many will it pick up with 3 batteries?",
			Options: []string{"9", "10", "12", "16"},
			answer:  "C",
			why:     "The number goes up by 4 for each battery added. 8 + 4 = 12.",
		},
		{
			Text:    "Which part of a bar magnet can attract an iron nail that is not a magnet?",
			Options: []string{"Only the north pole", "Only the south pole", "Both the north pole and the south pole", "Neither of the poles"},
			answer:  "C",
			why:     "Both poles of a magnet attract magnetic materials such as iron.",
		},
		{
			Text:    "Three ring magnets are placed on a wooden rod. The top and middle rings stick together, but there is a gap between the middle and bottom rings. Where are like poles facing each other?",
			Options: []string{"Between the top and middle rings", "Between all the rings", "Nowhere", "Between the middle and bottom rings"},
			answer:  "D",
			why:     "Like poles repel, which makes the gap. The top and middle rings attract, so unlike poles are facing.",
		},
		{
			Text:    "Which two objects do not pull or push each other with a magnetic force?",
			Options: []string{"A magnet and an iron nail", "An iron nail that is not a magnet and a wooden block", "Two bar magnets", "A magnet and a steel spoon"},
			answer:  "B",
			why:     "A magnetic force needs at least one magnet. Neither the nail nor the block is a magnet.",
		},
	}},
}
