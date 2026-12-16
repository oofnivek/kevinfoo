package science

// p6Paper1 is P6 Science Paper 1. Options are A to D in order.
var p6Paper1 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "What is a force?",
			Options: []string{"A type of material", "A push or a pull", "A living thing", "A unit of time"},
			answer:  "B",
			why:     "We use a force whenever we push or pull something.",
		},
		{
			Text:    "A girl lets go of a ball and it falls to the ground. Which force pulls the ball down?",
			Options: []string{"Gravitational force", "Magnetic force", "Elastic spring force", "Frictional force"},
			answer:  "A",
			why:     "The Earth pulls all objects towards it with gravitational force.",
		},
		{
			Text:    "A book slides across a table, slows down and stops. Which force slows it down?",
			Options: []string{"Magnetic force", "Gravitational force", "Frictional force", "Elastic spring force"},
			answer:  "C",
			why:     "Friction acts between the book and the table, against the movement of the book.",
		},
		{
			Text:    "A spring is stretched by hand. What does the spring do?",
			Options: []string{"It pushes the hand further away.", "It stops having any mass.", "It pulls back on the hand.", "It becomes a magnet."},
			answer:  "C",
			why:     "A stretched spring exerts an elastic spring force that tries to bring it back to its original length.",
		},
		{
			Text:    "Siti squeezes a lump of soft clay. What does this show that a force can do?",
			Options: []string{"Change clay into metal", "Make an object disappear", "Change the mass of an object", "Change the shape of an object"},
			answer:  "D",
			why:     "The squeeze is a force. It changes the shape of the clay, but not its mass.",
		},
		{
			Text:    "Why does an object on Earth have weight?",
			Options: []string{"The Earth pulls it with gravitational force.", "It is pushed up by the air.", "It is a magnet.", "It rubs against the ground."},
			answer:  "A",
			why:     "Weight is caused by the gravitational force acting on an object.",
		},
		{
			Text:    "Which force can make an iron nail move towards a magnet before they touch?",
			Options: []string{"Magnetic force", "Frictional force", "Elastic spring force", "The weight of the magnet"},
			answer:  "A",
			why:     "Magnetic force can act without the objects touching each other.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "What is a producer in a food chain?",
			Options: []string{"A living thing that eats only animals", "An animal that eats plants", "A living thing that breaks down dead matter", "A living thing that makes its own food"},
			answer:  "D",
			why:     "Plants are producers. They make food using light energy.",
		},
		{
			Text:    "In the food chain grass → grasshopper → frog → snake, which animal is the predator of the frog?",
			Options: []string{"Grass", "Grasshopper", "Snake", "There is no predator of the frog"},
			answer:  "C",
			why:     "A predator hunts and eats other animals. The snake eats the frog.",
		},
		{
			Text:    "What is a population?",
			Options: []string{"All the living things in the world", "Organisms of the same kind living in the same place at the same time", "One animal living by itself", "All the non-living things in a habitat"},
			answer:  "B",
			why:     "For example, all the guppies in one pond at the same time form a population.",
		},
		{
			Text:    "A pond has populations of water lilies, snails, frogs and fish. What do all these populations together form?",
			Options: []string{"An organism", "A single population", "A food chain with no producers", "A community"},
			answer:  "D",
			why:     "A community is made up of different populations living together in one place.",
		},
		{
			Text:    "What do decomposers do?",
			Options: []string{"Make food using sunlight", "Break down dead plants, dead animals and waste", "Hunt large animals", "Pollinate flowers"},
			answer:  "B",
			why:     "Bacteria and fungi are decomposers. They break dead matter down into simpler substances.",
		},
		{
			Text:    "Which animal is most likely to be found living in a mangrove swamp?",
			Options: []string{"Polar bear", "Camel", "Earthworm in dry sand", "Mudskipper"},
			answer:  "D",
			why:     "Mudskippers are suited to the muddy, salty conditions of a mangrove swamp.",
		},
		{
			Text:    "A stick insect looks like a twig. How does this help it?",
			Options: []string{"It can make its own food.", "It can fly faster.", "Predators find it hard to see.", "It attracts more predators."},
			answer:  "C",
			why:     "Looking like its surroundings helps the insect to avoid being eaten.",
		},
		{
			Text:    "Which of these has a positive impact on the environment?",
			Options: []string{"Cutting down a forest", "Planting trees on bare land", "Dumping waste into a river", "Burning rubbish in the open"},
			answer:  "B",
			why:     "Planting trees, called reforestation, gives animals homes and food.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "What does a plant make during photosynthesis?",
			Options: []string{"Sugar and carbon dioxide", "Sugar and oxygen", "Water and carbon dioxide", "Soil and oxygen"},
			answer:  "B",
			why:     "The plant makes sugar as its food and gives out oxygen.",
		},
		{
			Text:    "Which gas does a plant need for photosynthesis?",
			Options: []string{"Oxygen", "Nitrogen", "Helium", "Carbon dioxide"},
			answer:  "D",
			why:     "The plant takes in carbon dioxide from the air through tiny openings on its leaves.",
		},
		{
			Text:    "What is the name of the green substance in leaves that traps light for photosynthesis?",
			Options: []string{"Sugar", "Pollen", "Starch", "Chlorophyll"},
			answer:  "D",
			why:     "Chlorophyll gives leaves their green colour and traps light energy.",
		},
		{
			Text:    "Living things get energy by releasing it from food. What is this process called?",
			Options: []string{"Respiration", "Photosynthesis", "Pollination", "Evaporation"},
			answer:  "A",
			why:     "Respiration releases the energy that living things need to stay alive.",
		},
		{
			Text:    "What is the Earth's main source of light and heat?",
			Options: []string{"The Sun", "The Moon", "Volcanoes", "Street lamps"},
			answer:  "A",
			why:     "The Sun gives us most of our light and heat energy.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "Which form of energy does a moving car have because it is moving?",
			Options: []string{"Sound energy only", "Light energy only", "No energy", "Kinetic energy"},
			answer:  "D",
			why:     "Any moving object has kinetic energy.",
		},
		{
			Text:    "What is the main energy change in a battery-powered torch that is switched on?",
			Options: []string{"Potential energy → electrical energy → light energy", "Light energy → electrical energy → potential energy", "Sound energy → electrical energy → light energy", "Kinetic energy → sound energy → light energy"},
			answer:  "A",
			why:     "The battery stores potential energy. It changes into electrical energy, which the bulb changes into light, and some heat.",
		},
		{
			Text:    "A flower pot is on a high shelf. Which form of energy does it have because of its height?",
			Options: []string{"Kinetic energy", "Sound energy", "Potential energy", "Electrical energy"},
			answer:  "C",
			why:     "A raised object has stored energy, called potential energy.",
		},
		{
			Text:    "What useful energy change takes place in an electric fan?",
			Options: []string{"Kinetic energy → electrical energy", "Electrical energy → kinetic energy", "Light energy → kinetic energy", "Electrical energy → light energy"},
			answer:  "B",
			why:     "The fan uses electrical energy to turn its blades.",
		},
		{
			Text:    "Which appliance is designed to change electrical energy into sound energy?",
			Options: []string{"Toaster", "Reading lamp", "Radio", "Iron"},
			answer:  "C",
			why:     "We use a radio to hear sound. The others are used for heat or light.",
		},
	}},
}
