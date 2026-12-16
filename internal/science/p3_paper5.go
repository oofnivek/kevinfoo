package science

// p3Paper5 is P3 Science Paper 5. Options are A to D in order.
var p3Paper5 = []Topic{
	{Name: "Living things", Questions: []Question{
		{
			Text:    "The leaves of a mimosa plant fold up when someone touches them. Which characteristic of living things does this show?",
			Options: []string{"Living things need food.", "Living things reproduce.", "Living things respond to changes.", "Living things grow."},
			answer:  "C",
			why:     "The plant reacts to being touched. Reacting to a change is called responding.",
		},
		{
			Text:    "Two similar potted plants were kept in the same bright, airy place. Plant X was watered but plant Y was not. After some weeks, only plant Y had died. What does this show?",
			Options: []string{"Plants need soil to stay alive.", "Plants do not need air.", "Plants do not need light.", "Plants need water to stay alive."},
			answer:  "D",
			why:     "The only difference was the water, so plant Y died because it had no water.",
		},
		{
			Text:    "An animal has feathers, a beak and two wings. Which group does it belong to?",
			Options: []string{"Insects", "Mammals", "Birds", "Amphibians"},
			answer:  "C",
			why:     "Only birds have feathers.",
		},
		{
			Text:    "An animal has fins and scales, and it breathes through gills all its life. Which group does it belong to?",
			Options: []string{"Birds", "Fish", "Mammals", "Reptiles"},
			answer:  "B",
			why:     "Fish live in water. They have fins and take in air from the water through their gills.",
		},
		{
			Text:    "An animal has smooth, moist skin. Its young live in water, but the adult can live on land. Which group does it belong to?",
			Options: []string{"Reptiles", "Fish", "Insects", "Amphibians"},
			answer:  "D",
			why:     "Frogs and toads are amphibians. Reptiles have dry, scaly skin.",
		},
		{
			Text:    "A baker mixes yeast with warm water and a little sugar. Why is the sugar added?",
			Options: []string{"It turns the yeast into a plant.", "It kills the yeast.", "It stops the yeast from growing.", "The yeast uses it as food."},
			answer:  "D",
			why:     "Yeast is a living thing. Like all living things, it needs food.",
		},
	}},
	{Name: "Materials", Questions: []Question{
		{
			Text:    "Why is ceramic a suitable material for soup bowls?",
			Options: []string{"It is waterproof and keeps its shape.", "It is flexible and absorbs water.", "It lets most light pass through.", "It is soft and easy to fold."},
			answer:  "A",
			why:     "The bowl must hold soup without leaking or bending.",
		},
		{
			Text:    "Why is fabric, and not wood, used to make shirts?",
			Options: []string{"Fabric is flexible.", "Fabric is stiff.", "Fabric is always waterproof.", "Fabric is harder than wood."},
			answer:  "A",
			why:     "A shirt must bend as we move. Fabric bends easily, but wood is stiff.",
		},
		{
			Text:    "The same amount of water was poured onto four sheets of the same size. The amount that passed through was 8 ml for P, 0 ml for Q, 3 ml for R and 5 ml for S. All the sheets are light and easy to fold, and Q did not absorb any water. Which is best for an umbrella?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "B",
			why:     "No water passed through Q or was absorbed by it, so it is waterproof.",
		},
		{
			Text:    "A stool, a spoon and a chopping board can all be made of wood. What does this show?",
			Options: []string{"One material can be used to make many different objects.", "Every object is made of wood.", "One object can have only one use.", "Wood can be used for furniture only."},
			answer:  "A",
			why:     "Wood has properties that make it useful for many things.",
		},
		{
			Text:    "A ball of modelling clay sinks in water. The same clay is shaped into a bowl and it floats. What does this show?",
			Options: []string{"Clay always floats in water.", "The shape of an object can affect whether it floats.", "Clay changes into wood when it is shaped.", "All bowls float and all balls sink."},
			answer:  "B",
			why:     "The clay is the same material. Only its shape was changed.",
		},
		{
			Text:    "Which material should be used for a shop window so that people can see the things inside clearly?",
			Options: []string{"Wood", "Metal", "Clear glass", "Cardboard"},
			answer:  "C",
			why:     "Clear glass lets most light pass through. The other materials do not let light through.",
		},
		{
			Text:    "Ahmad hangs the same weight on three rods to compare how flexible the materials are. The rods are equally thick, but the wooden rod is much longer than the others. Why is the test not fair?",
			Options: []string{"The rods are made of different materials.", "The same weight was used.", "The rods have different lengths.", "The rods are equally thick."},
			answer:  "C",
			why:     "Only the material should be different. A longer rod bends more easily, so the lengths must be the same.",
		},
	}},
	{Name: "Life cycles", Questions: []Question{
		{
			Text:    "What is the correct order of the stages in the life cycle of a chicken?",
			Options: []string{"Chick, egg, pupa, adult chicken", "Egg, nymph, adult chicken", "Egg, larva, pupa, adult chicken", "Egg, chick, adult chicken"},
			answer:  "D",
			why:     "A chicken has three stages. The chick hatches from the egg and grows into an adult.",
		},
		{
			Text:    "Which of these animals has a pupa stage in its life cycle?",
			Options: []string{"Chicken", "Beetle", "Grasshopper", "Cockroach"},
			answer:  "B",
			why:     "A beetle has four stages: egg, larva, pupa and adult. The others have three stages and no pupa.",
		},
		{
			Text:    "How is a chick like an adult chicken?",
			Options: []string{"It can lay eggs.", "It is the same size.", "It has long tail feathers.", "It has two legs and a beak."},
			answer:  "D",
			why:     "The chick looks similar to the adult in some ways, but it is smaller and cannot lay eggs yet.",
		},
		{
			Text:    "A balsam plant grew from a seed into an adult plant in about 2 months. A papaya plant took about 8 months. What does this show?",
			Options: []string{"All plants become adults after 2 months.", "Different plants take different lengths of time to become adults.", "Papaya plants do not have a young plant stage.", "Balsam plants do not grow from seeds."},
			answer:  "B",
			why:     "Both plants have the same stages, but one took longer to grow up.",
		},
		{
			Text:    "In which stages of its life cycle does a mosquito live in water?",
			Options: []string{"Egg, larva and pupa", "Adult only", "Larva and adult", "Pupa and adult"},
			answer:  "A",
			why:     "Mosquitoes lay their eggs on or near water. The larvae and pupae live in water, and the adult flies.",
		},
		{
			Text:    "Why is the word 'cycle' used in 'life cycle'?",
			Options: []string{"All animals move around in circles.", "Each animal lives forever.", "The stages happen again and again with each new generation.", "Adults turn back into eggs."},
			answer:  "C",
			why:     "Adults produce young, and the young go through the same stages as their parents.",
		},
	}},
	{Name: "Magnets", Questions: []Question{
		{
			Text:    "Which two things can one magnet do to another magnet without touching it?",
			Options: []string{"Cut it and melt it", "Paint it and fold it", "Break it and bend it", "Push it and pull it"},
			answer:  "D",
			why:     "Like poles push each other away. Unlike poles pull each other closer.",
		},
		{
			Text:    "A bar magnet is cut into two equal pieces. What poles will each piece have?",
			Options: []string{"One north pole and one south pole", "Only a north pole", "Only a south pole", "No poles at all"},
			answer:  "A",
			why:     "Every magnet has two poles, so each piece becomes a smaller magnet with both poles.",
		},
		{
			Text:    "Why are the tips of some screwdrivers magnetic?",
			Options: []string{"To make the screwdriver lighter", "To hold steel screws in place", "To hold plastic screws in place", "To make the handle waterproof"},
			answer:  "B",
			why:     "Steel is a magnetic material, so the screw sticks to the tip and does not drop.",
		},
		{
			Text:    "An iron nail with a coil of wire around it is connected to a battery, and it holds up some pins. What happens when the battery is disconnected?",
			Options: []string{"More pins stick to the nail.", "The pins drop.", "The pins turn into magnets that never lose their magnetism.", "Nothing changes, and the nail gets stronger."},
			answer:  "B",
			why:     "The iron nail is a magnet only while electricity flows through the coil.",
		},
		{
			Text:    "Which is the correct way to stroke an iron nail with a magnet to make it a magnet?",
			Options: []string{"In one direction, lifting the magnet after each stroke", "Backwards and forwards quickly", "In a different direction each time", "By tapping the nail with the magnet once"},
			answer:  "A",
			why:     "The nail must be stroked many times in the same direction with the same pole.",
		},
		{
			Text:    "A magnet's north pole and south pole are brought near one end of three bars. X is attracted by both poles. Y is attracted by one pole and pushed away by the other. Z is not affected by either pole. Which bar is a magnet?",
			Options: []string{"X", "Z", "Y", "X and Z"},
			answer:  "C",
			why:     "Only a magnet can be pushed away by another magnet. X is a magnetic material and Z is not magnetic.",
		},
	}},
}
