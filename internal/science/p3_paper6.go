package science

// p3Paper6 is P3 Science Paper 6. Options are A to D in order.
var p3Paper6 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "An animal has dry, scaly skin and lays its eggs on land. It has no feathers and no hair. Which group does it belong to?",
			Options: []string{"Amphibians", "Birds", "Reptiles", "Mammals"},
			answer:  "C",
			why:     "Snakes, lizards and turtles are reptiles. Amphibians have moist skin without scales.",
		},
		{
			Text:    "Priya puts plants into two groups. Group 1 has a fern and a moss. Group 2 has a rose and a sunflower. How did she group them?",
			Options: []string{"By whether they are living things", "By whether they need water", "By whether they have flowers", "By whether they have green parts"},
			answer:  "C",
			why:     "Ferns and mosses are non-flowering plants. Roses and sunflowers are flowering plants.",
		},
		{
			Text:    "Some bacteria are used to make yoghurt from milk. What does this show?",
			Options: []string{"Some bacteria are useful to people.", "All bacteria make us ill.", "Bacteria are non-living things.", "Bacteria are a type of plant."},
			answer:  "A",
			why:     "Some bacteria are harmful, but others help us to make food.",
		},
		{
			Text:    "Animal P has feathers. Animal Q has hair. Animal R has fins and gills. Animal S has six legs. Which animal is a mammal?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "B",
			why:     "Mammals have hair or fur. P is a bird, R is a fish and S is an insect.",
		},
		{
			Text:    "Two slices of the same bread were kept in the same warm place. One was moist and the other was completely dry. Mould grew only on the moist slice. What does this show?",
			Options: []string{"Mould needs light to grow.", "Mould can grow without food.", "Mould is a non-living thing.", "Mould needs water to grow."},
			answer:  "D",
			why:     "The only difference was the water in the bread.",
		},
		{
			Text:    "A dog gives birth to four puppies. Which characteristic of living things does this show?",
			Options: []string{"Living things reproduce.", "Living things need air.", "Living things respond to light.", "Living things need water."},
			answer:  "A",
			why:     "To reproduce is to make more of the same kind.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "Why is metal, and not paper, used to make a ladder?",
			Options: []string{"Metal is strong enough to carry a heavy load.", "Metal is easy to tear.", "Metal floats on water.", "Metal lets light pass through."},
			answer:  "A",
			why:     "A ladder must hold a person's weight without breaking.",
		},
		{
			Text:    "An umbrella has a metal rod, a plastic handle and a fabric cover. Why are different materials used?",
			Options: []string{"One material can never be used for more than one part.", "All the parts must be flexible.", "All the parts must float.", "Each part needs different properties."},
			answer:  "D",
			why:     "For example, the rod must be strong and stiff, but the cover must fold easily.",
		},
		{
			Text:    "A torch shines on a light sensor through four sheets. The reading is 90 units for P, 50 for Q, 10 for R and 0 for S. Which material is best for swimming goggles?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "A",
			why:     "P lets the most light through, so the swimmer can see most clearly.",
		},
		{
			Text:    "Why are gloves for washing dishes made of rubber?",
			Options: []string{"Rubber is stiff and absorbs water.", "Rubber is transparent and breaks easily.", "Rubber absorbs water and tears easily.", "Rubber is waterproof and flexible."},
			answer:  "D",
			why:     "The gloves keep hands dry and bend when the fingers move.",
		},
		{
			Text:    "Group 1 has a rubber band, a sock and a plastic bag. Group 2 has a ceramic plate, a brick and a glass jar. How were the objects grouped?",
			Options: []string{"By their price", "By how flexible they are", "By whether they are living things", "By whether they are used in the kitchen"},
			answer:  "B",
			why:     "The objects in Group 1 bend easily without breaking. Those in Group 2 do not.",
		},
		{
			Text:    "A rope breaks when it carries more than 30 kg. Which load can it carry safely?",
			Options: []string{"25 kg", "35 kg", "45 kg", "60 kg"},
			answer:  "A",
			why:     "25 kg is less than 30 kg. The other loads would break the rope.",
		},
		{
			Text:    "Which is the best thing to use to make a simple raft that floats on a river?",
			Options: []string{"Bricks", "Wooden logs", "Steel bars", "Glass marbles"},
			answer:  "B",
			why:     "Wooden logs float on water. Bricks, steel bars and glass marbles sink.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "How is a young grasshopper different from an adult grasshopper?",
			Options: []string{"It has eight legs.", "It lives in water.", "It looks like a worm.", "Its wings are not fully grown."},
			answer:  "D",
			why:     "The nymph looks like the adult, but it is smaller and cannot fly yet.",
		},
		{
			Text:    "Which two animals both have four stages in their life cycles?",
			Options: []string{"Chicken and frog", "Butterfly and mosquito", "Frog and butterfly", "Grasshopper and cockroach"},
			answer:  "B",
			why:     "Both have the stages egg, larva, pupa and adult. Frogs, chickens, grasshoppers and cockroaches have three stages.",
		},
		{
			Text:    "Where do most frogs lay their eggs?",
			Options: []string{"In a nest made of twigs", "In water", "Inside a fruit", "On a dry rock"},
			answer:  "B",
			why:     "The tadpoles that hatch live in water, so the eggs are laid there.",
		},
		{
			Text:    "A beetle spent 7 days as an egg, 60 days as a larva, 14 days as a pupa and 90 days as an adult. Which was its shortest stage?",
			Options: []string{"Egg", "Larva", "Pupa", "Adult"},
			answer:  "A",
			why:     "7 days is less than 14, 60 and 90 days.",
		},
		{
			Text:    "All the butterfly pupae in a small garden were eaten by birds. What is the most likely effect soon after?",
			Options: []string{"The pupae will turn back into larvae.", "More adult butterflies will appear in the garden.", "Fewer new adult butterflies will appear in the garden.", "The birds will lay butterfly eggs."},
			answer:  "C",
			why:     "Adult butterflies come out of pupae, so without pupae fewer adults will appear.",
		},
		{
			Text:    "A tomato plant was 5 cm tall on Day 10, 12 cm on Day 20, 25 cm on Day 30 and 28 cm on Day 40. During which time did it grow the most?",
			Options: []string{"Day 10 to Day 20", "Day 30 to Day 40", "It grew the same amount each time.", "Day 20 to Day 30"},
			answer:  "D",
			why:     "It grew 7 cm, then 13 cm, then 3 cm. The biggest increase was from Day 20 to Day 30.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "The same iron nail and battery were used to make electromagnets. With 10 coils of wire it picked up 3 pins, with 20 coils 6 pins and with 30 coils 9 pins. What does this show?",
			Options: []string{"More coils made the electromagnet stronger.", "More coils made the electromagnet weaker.", "The number of coils made no difference.", "The pins were made of plastic."},
			answer:  "A",
			why:     "The electromagnet picked up more pins as the number of coils increased.",
		},
		{
			Text:    "A crane in a scrapyard uses an electromagnet to move old cars. Why is an electromagnet better than an ordinary magnet for this job?",
			Options: []string{"It can pick up wood and glass.", "It works without electricity.", "It can be switched off to drop the car.", "It never pulls on steel."},
			answer:  "C",
			why:     "When the electricity is switched off, the electromagnet loses its magnetism and lets go.",
		},
		{
			Text:    "The north pole of a magnet pushes away end P of another magnet. What is end P?",
			Options: []string{"A south pole", "Both a north pole and a south pole", "A north pole", "Not a pole"},
			answer:  "C",
			why:     "Like poles repel, so end P must also be a north pole.",
		},
		{
			Text:    "A steel pin does not move when a magnet is 10 cm away, but it jumps to the magnet when it is 1 cm away. What does this show?",
			Options: []string{"The pull of a magnet is stronger when it is further away.", "A magnet must touch a pin to attract it.", "The pin is not a magnetic material.", "The pull of a magnet is stronger when it is nearer."},
			answer:  "D",
			why:     "The pin moved only when the magnet was close enough to pull it strongly.",
		},
		{
			Text:    "A bar magnet is placed right beside a compass. The compass needle turns and no longer points north. Why?",
			Options: []string{"The needle has turned into plastic.", "The bar magnet pushes or pulls the needle.", "The bar magnet heats the needle.", "The Earth has moved."},
			answer:  "B",
			why:     "The needle is a small magnet, so another magnet nearby can make it turn.",
		},
		{
			Text:    "Which of these will most likely make a magnet lose its magnetism?",
			Options: []string{"Putting it in a paper box", "Painting it blue", "Heating it strongly", "Tying a string around it"},
			answer:  "C",
			why:     "Strong heating, dropping or hammering can make a magnet weaker or lose its magnetism.",
		},
	}},
}
