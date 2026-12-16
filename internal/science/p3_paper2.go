package science

// p3Paper2 is P3 Science Paper 2. Options are A to D in order.
var p3Paper2 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "Which of these shows that a kitten is a living thing but a toy car is not?",
			Options: []string{"It can move.", "It can make sounds.", "It grows bigger over time.", "It has a colour."},
			answer:  "C",
			why:     "Only living things grow. A toy car can also move, make sounds and have a colour.",
		},
		{
			Text:    "Which group has only non-living things?",
			Options: []string{"Fern, rock, cup", "Chair, water, stone", "Ant, spoon, book", "Mushroom, coin, sand"},
			answer:  "B",
			why:     "Chairs, water and stones are all non-living. The fern, ant and mushroom are living things.",
		},
		{
			Text:    "A penguin cannot fly. Why is it still a bird?",
			Options: []string{"It has feathers.", "It can swim.", "It lives in cold places.", "It eats fish."},
			answer:  "A",
			why:     "All birds have feathers, and only birds have them. Some birds cannot fly.",
		},
		{
			Text:    "What is one difference between a fern and a mushroom?",
			Options: []string{"The mushroom is a living thing but the fern is not.", "The mushroom has green leaves but the fern does not.", "The fern can walk but the mushroom cannot.", "The fern can make its own food but the mushroom cannot."},
			answer:  "D",
			why:     "A fern is a plant, so it makes its own food. A mushroom is a fungus and cannot.",
		},
		{
			Text:    "Which of these animals is a mammal?",
			Options: []string{"Penguin", "Shark", "Bat", "Crocodile"},
			answer:  "C",
			why:     "A bat has hair and feeds its young with milk. A penguin is a bird, a shark is a fish and a crocodile is a reptile.",
		},
		{
			Text:    "Which of these plants does not have flowers?",
			Options: []string{"Hibiscus", "Bird's nest fern", "Rose", "Orchid"},
			answer:  "B",
			why:     "Ferns are non-flowering plants. They reproduce from spores instead of seeds.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "A swimming float should be made of a material that",
			Options: []string{"absorbs water and sinks", "breaks easily when it is pressed", "lets most light pass through", "floats on water and does not absorb water"},
			answer:  "D",
			why:     "A float must stay on top of the water, so it should float and stay dry inside.",
		},
		{
			Text:    "Why are bath towels made of cotton instead of plastic?",
			Options: []string{"Cotton absorbs water well.", "Cotton is waterproof.", "Cotton is stiff.", "Cotton is transparent."},
			answer:  "A",
			why:     "A towel dries us by absorbing water. Plastic does not absorb water.",
		},
		{
			Text:    "Ali shone a torch at three sheets. Most of the light passed through X, some passed through Y and none passed through Z. Which sheet would make the best curtain for keeping a room dark?",
			Options: []string{"Sheet X", "Sheet Y", "Sheet Z", "All three are equally good."},
			answer:  "C",
			why:     "Sheet Z does not let any light pass through, so it keeps the room darkest.",
		},
		{
			Text:    "Which object can be bent easily without breaking?",
			Options: []string{"Ceramic plate", "Rubber band", "Glass cup", "Clay brick"},
			answer:  "B",
			why:     "Rubber is flexible. Ceramic, glass and brick are stiff and break instead of bending.",
		},
		{
			Text:    "Four cloths of the same size were dipped in water. P absorbed 10 ml, Q absorbed 5 ml, R absorbed 15 ml and S absorbed 25 ml. Which cloth is best for wiping up spilled water?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "D",
			why:     "S absorbed the most water, so it is best for wiping up a spill.",
		},
		{
			Text:    "An iron nail can scratch a block of wood, but the wood cannot scratch the nail. What does this show?",
			Options: []string{"Iron is harder than wood.", "Wood is harder than iron.", "Iron can float on water.", "Wood is waterproof."},
			answer:  "A",
			why:     "A harder material can scratch a softer one.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "What is the best way to stop mosquitoes from breeding at home?",
			Options: []string{"Keep the windows open.", "Remove still water from pails and flower pot plates.", "Keep the lights on at night.", "Water the plants in the evening."},
			answer:  "B",
			why:     "Mosquito larvae and pupae live in still water. Without it, they cannot become adults.",
		},
		{
			Text:    "How are the life cycles of a chicken and a cockroach alike?",
			Options: []string{"Both have three stages.", "Both have a pupa stage.", "Both have a stage that lives in water.", "Both have a larva stage."},
			answer:  "A",
			why:     "The stages are egg, chick and adult for a chicken, and egg, nymph and adult for a cockroach.",
		},
		{
			Text:    "The life cycle of a frog is egg, then stage X, then adult frog. What is stage X?",
			Options: []string{"Pupa", "Nymph", "Caterpillar", "Tadpole"},
			answer:  "D",
			why:     "A tadpole hatches from a frog's egg and grows into an adult frog.",
		},
		{
			Text:    "At which stage of its life cycle does a butterfly eat many leaves and grow quickly?",
			Options: []string{"Egg", "Pupa", "Larva", "Adult"},
			answer:  "C",
			why:     "The larva, or caterpillar, eats leaves. The pupa does not eat and the adult feeds mostly on nectar.",
		},
		{
			Text:    "Which part usually grows out of a seed first?",
			Options: []string{"Leaf", "Root", "Flower", "Fruit"},
			answer:  "B",
			why:     "The root grows out first. It holds the young plant in place and takes in water.",
		},
		{
			Text:    "Siti put bean seeds on wet cotton wool in dish 1 and on dry cotton wool in dish 2. Both dishes were kept in the same warm place. Only the seeds in dish 1 germinated. What does this show?",
			Options: []string{"Seeds need water to germinate.", "Seeds need light to germinate.", "Seeds need soil to germinate.", "Seeds need air to germinate."},
			answer:  "A",
			why:     "Water was the only difference between the two dishes, so the seeds needed water.",
		},
		{
			Text:    "A seedling has just grown out of a seed and has no green leaves yet. Where does it get its food?",
			Options: []string{"From the soil", "From the air", "From the water", "From the food stored in the seed"},
			answer:  "D",
			why:     "The seed stores food for the seedling until its leaves can make food.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "In which group will a magnet attract all the objects?",
			Options: []string{"Copper coin, gold ring, steel pin", "Plastic comb, iron nail, eraser", "Steel needle, iron nail, steel paper clip", "Aluminium foil, glass rod, iron key"},
			answer:  "C",
			why:     "Iron and steel are magnetic materials. Each of the other groups has objects that are not magnetic.",
		},
		{
			Text:    "Why is there a magnet in the door of a refrigerator?",
			Options: []string{"To keep the door tightly closed", "To make the food cold", "To light up the inside", "To make the door lighter"},
			answer:  "A",
			why:     "The magnet attracts the steel frame, so the door stays shut and cold air stays in.",
		},
		{
			Text:    "A magnet can attract a steel paper clip through a sheet of paper. What does this show?",
			Options: []string{"Paper is a magnet.", "Magnetism can pass through paper.", "Paper is a magnetic material.", "The paper clip is made of plastic."},
			answer:  "B",
			why:     "Magnetism can pass through non-magnetic materials such as thin paper.",
		},
		{
			Text:    "John strokes an iron nail many times in the same direction with one end of a strong magnet. What will happen to the nail?",
			Options: []string{"It will turn into copper.", "It will become longer.", "It will no longer be attracted by magnets.", "It will become a magnet."},
			answer:  "D",
			why:     "Stroking iron in one direction with a magnet turns it into a magnet for a while.",
		},
		{
			Text:    "Two ring magnets are placed on a wooden rod. The top ring floats above the bottom ring. Why?",
			Options: []string{"The rings are made of wood.", "Unlike poles are facing each other.", "Like poles are facing each other.", "The rings have lost their magnetism."},
			answer:  "C",
			why:     "Like poles repel, so the bottom ring pushes the top ring up.",
		},
		{
			Text:    "Some iron filings are mixed with sand. What is the easiest way to take out the iron filings?",
			Options: []string{"Move a magnet over the mixture.", "Pick them out with a wooden spoon.", "Add water and stir.", "Shake the mixture."},
			answer:  "A",
			why:     "The magnet attracts the iron filings but not the sand.",
		},
	}},
}
