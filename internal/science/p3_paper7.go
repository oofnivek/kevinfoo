package science

// p3Paper7 is P3 Science Paper 7. Options are A to D in order.
var p3Paper7 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "Which animal does not belong to the same group as the others: frog, toad, lizard or newt?",
			Options: []string{"Frog", "Toad", "Newt", "Lizard"},
			answer:  "D",
			why:     "A lizard is a reptile with dry, scaly skin. Frogs, toads and newts are amphibians.",
		},
		{
			Text:    "A cloud can move and become bigger. Why is it not a living thing?",
			Options: []string{"It is white.", "It is high up in the sky.", "It is larger than an animal.", "It does not need food and cannot reproduce."},
			answer:  "D",
			why:     "Living things need food, water and air, and can reproduce. A cloud cannot do all these things.",
		},
		{
			Text:    "Pupils find a bird sitting on eggs in the school garden. What is the best thing to do?",
			Options: []string{"Watch quietly from far away", "Take the eggs to class", "Shake the branch to see the bird fly", "Move the nest to another tree"},
			answer:  "A",
			why:     "Watching from far away lets us learn about the bird without harming it or its eggs.",
		},
		{
			Text:    "How are birds, fish and insects alike?",
			Options: []string{"They cannot make their own food.", "They all have feathers.", "They all have gills.", "They all have six legs."},
			answer:  "A",
			why:     "They are all animals. Animals eat plants or other animals because they cannot make food.",
		},
		{
			Text:    "Why should we wash our hands with soap before we eat?",
			Options: []string{"To help mould grow on our hands", "To make our skin waterproof", "To help bacteria reproduce", "To remove harmful bacteria"},
			answer:  "D",
			why:     "Some bacteria on our hands can make us ill if they get into our food.",
		},
		{
			Text:    "Group X has a fern, a rose and a moss. Group Y has a mushroom, a mould and a yeast. What is the name of Group Y?",
			Options: []string{"Plants", "Insects", "Bacteria", "Fungi"},
			answer:  "D",
			why:     "Mushrooms, moulds and yeasts are fungi. They do not make their own food. Group X has plants.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "A plastic ruler is stiff, but a plastic bag is flexible. What does this show?",
			Options: []string{"All types of plastic are stiff.", "Different types of plastic can have different properties.", "The bag is not made of a material.", "All types of plastic are flexible."},
			answer:  "B",
			why:     "There are many types of plastic, so plastic can be used to make many kinds of objects.",
		},
		{
			Text:    "Why are school bags often made of strong fabric instead of paper?",
			Options: []string{"Strong fabric does not tear easily.", "Paper is heavier than all fabrics.", "Strong fabric breaks like glass.", "Paper is stronger than fabric."},
			answer:  "A",
			why:     "A school bag must carry heavy books every day without tearing.",
		},
		{
			Text:    "Why are ceramic tiles, and not carpet, used on bathroom floors?",
			Options: []string{"Ceramic is soft to lie on.", "Carpet is waterproof.", "Ceramic does not absorb water.", "Ceramic is flexible."},
			answer:  "C",
			why:     "Bathroom floors often get wet. Tiles can be wiped dry, but a carpet would soak up the water.",
		},
		{
			Text:    "An orange with its peel floats in water. After it is peeled, it sinks. What does this show?",
			Options: []string{"The peel makes the orange sink.", "All fruits sink in water.", "The peel helps the orange to float.", "The orange is heavier with no peel."},
			answer:  "C",
			why:     "The peel has many tiny pockets of air, which help the orange to float.",
		},
		{
			Text:    "A thin copper wire can be bent easily, but a thick copper rod is very hard to bend. What does this show?",
			Options: []string{"Copper is never flexible.", "The thickness of an object affects how easily it bends.", "Copper wire is not made of metal.", "Thick objects always bend more easily."},
			answer:  "B",
			why:     "Both are made of copper. Only the thickness is different.",
		},
		{
			Text:    "Shelves of the same size are made of different materials. Shelf P breaks under 5 books, shelf Q under 3 books and shelf R under 8 books. All the books are the same. What is the order from the weakest to the strongest?",
			Options: []string{"P, Q, R", "R, P, Q", "Q, R, P", "Q, P, R"},
			answer:  "D",
			why:     "The weakest shelf breaks under the fewest books. Q broke under 3, P under 5 and R under 8.",
		},
		{
			Text:    "Which material is the most suitable for the door of a changing room at a swimming pool?",
			Options: []string{"Clear glass", "Plastic that does not let light through", "Clear plastic", "Paper"},
			answer:  "B",
			why:     "People must not be able to see through the door, and it must not be spoilt by water.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "Which animal's young lives in water while its adult can live on land?",
			Options: []string{"Chicken", "Grasshopper", "Frog", "Cockroach"},
			answer:  "C",
			why:     "A tadpole lives in water. The young of the other three live on land.",
		},
		{
			Text:    "Why does a hen sit on her eggs for many days?",
			Options: []string{"To keep the eggs warm", "To break the eggs", "To feed the eggs with grain", "To keep the eggs wet"},
			answer:  "A",
			why:     "The chicks inside the eggs need warmth to develop before they hatch.",
		},
		{
			Text:    "What is the correct order of the stages in the life cycle of a grasshopper?",
			Options: []string{"Egg, nymph, adult", "Egg, larva, pupa, adult", "Egg, pupa, adult", "Nymph, egg, pupa"},
			answer:  "A",
			why:     "A grasshopper has three stages. The nymph looks like a small adult.",
		},
		{
			Text:    "The caterpillars of a butterfly eat leaves, but the adults drink nectar from flowers. How does this help the butterflies?",
			Options: []string{"The adults do not need food.", "The young and the adults do not compete for the same food.", "The caterpillars can become adults without eating.", "The leaves turn into flowers."},
			answer:  "B",
			why:     "There is enough food for both because they eat different things.",
		},
		{
			Text:    "A farmer collects seeds from adult maize plants and plants them. What will grow from the seeds?",
			Options: []string{"Young rice plants", "Adult maize plants at once", "Maize fruits without any plants", "Young maize plants"},
			answer:  "D",
			why:     "A seed grows into a young plant of the same kind, which later becomes an adult plant.",
		},
		{
			Text:    "How is the life cycle of a butterfly different from that of a frog?",
			Options: []string{"The butterfly does not lay eggs.", "The butterfly has no adult stage.", "The butterfly has a pupa stage.", "The butterfly has fewer stages."},
			answer:  "C",
			why:     "A butterfly has four stages, including a pupa. A frog has three stages: egg, tadpole and adult.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "Jo fixes a bar magnet on top of a toy car, with its north pole facing the back of the car. How can she push the car forward without touching it?",
			Options: []string{"Bring the south pole of another magnet near the back of the car", "Bring a wooden block near the back of the car", "Bring a plastic ruler near the back of the car", "Bring the north pole of another magnet near the back of the car"},
			answer:  "D",
			why:     "Two north poles repel, so the car is pushed forward. A south pole would pull the car backwards.",
		},
		{
			Text:    "In a fishing game, paper fish are picked up with a magnet on a string. Why does each paper fish have a steel paper clip on it?",
			Options: []string{"A magnet attracts paper but not steel.", "A magnet attracts steel but not paper.", "The clip makes the paper waterproof.", "The clip turns the paper into steel."},
			answer:  "B",
			why:     "Steel is a magnetic material. Paper is not, so the magnet cannot pick up the paper by itself.",
		},
		{
			Text:    "A magnet attracts an iron key but not a brass key. What does this show?",
			Options: []string{"All metals are attracted by a magnet.", "Not all metals are attracted by a magnet.", "Iron is not a metal.", "All keys are magnets."},
			answer:  "B",
			why:     "Iron and brass are both metals, but only iron is a magnetic material.",
		},
		{
			Text:    "Dan wants to find out which of three magnets is the strongest by counting the pins each one picks up. What should he keep the same?",
			Options: []string{"The type of pins", "The magnet he tests", "The number of pins picked up", "The strength of the magnets"},
			answer:  "A",
			why:     "Only the magnet should be changed. Heavier pins would be harder to pick up, so the pins must be the same.",
		},
		{
			Text:    "How can a compass help hikers in a forest?",
			Options: []string{"It shows how far they have walked.", "It tells them the time.", "It shows which direction is north.", "It shows the temperature."},
			answer:  "C",
			why:     "The compass needle points north and south, so the hikers can work out their direction.",
		},
		{
			Text:    "A small magnet is fixed to the frame of a cupboard. What should be fixed to the wooden door so that the magnet can keep it closed?",
			Options: []string{"A piece of plastic", "A piece of rubber", "A piece of steel", "A piece of copper"},
			answer:  "C",
			why:     "The magnet attracts steel and holds the door shut. Plastic, rubber and copper are not magnetic.",
		},
	}},
}
