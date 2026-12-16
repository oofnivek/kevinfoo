package science

// p6Paper8 is P6 Science Paper 8. Options are A to D in order.
var p6Paper8 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "A wooden block slides down a rough ramp. Which two forces affect how it moves along the ramp?",
			Options: []string{"Magnetic force and elastic spring force", "Magnetic force and frictional force", "Elastic spring force and gravitational force", "Gravitational force and frictional force"},
			answer:  "D",
			why:     "Gravity pulls the block down the ramp, and friction acts against its movement.",
		},
		{
			Text:    "Why is oil put between the moving metal parts of a machine?",
			Options: []string{"To increase friction so that the parts stop moving", "To reduce friction so that the parts wear out more slowly", "To make the parts heavier", "To make the parts stick together"},
			answer:  "B",
			why:     "Oil keeps the parts from rubbing directly against each other. It also reduces the heat produced.",
		},
		{
			Text:    "A small load stretches a spring from 8 cm to 11 cm without damaging it. The load is then removed. How long is the spring now?",
			Options: []string{"3 cm", "8 cm", "11 cm", "14 cm"},
			answer:  "B",
			why:     "A spring that is not stretched too far returns to its original length.",
		},
		{
			Text:    "Why is it hard to write with a pencil on very smooth glass?",
			Options: []string{"There is too much friction to move the pencil.", "Gravity does not act on glass.", "There is too little friction to rub the pencil lead off.", "The glass pushes the pencil away like a magnet."},
			answer:  "C",
			why:     "Friction between the pencil and rough paper rubs off bits of lead, which leave a mark. Smooth glass gives much less friction.",
		},
		{
			Text:    "Why is sand spread on icy roads in some cold countries?",
			Options: []string{"To reduce friction between the tyres and the road", "To make the cars lighter", "To increase friction between the tyres and the road", "To make the road smoother"},
			answer:  "C",
			why:     "Ice is smooth and slippery. The rough sand helps the tyres to grip the road.",
		},
		{
			Text:    "A clothes peg has a small metal spring. How does the spring help the peg to hold clothes on a line?",
			Options: []string{"It pulls the clothes with magnetic force.", "It pushes the peg closed on the clothes.", "It makes the clothes dry at once.", "It removes the weight of the clothes."},
			answer:  "B",
			why:     "When the peg is opened, the spring changes shape. It then exerts a force that closes the peg tightly.",
		},
		{
			Text:    "In which action is a pull used?",
			Options: []string{"Pressing a doorbell", "Kicking a football", "Squashing a paper cup under a foot", "Opening a drawer by its handle"},
			answer:  "D",
			why:     "A pull moves something towards us. The other actions are pushes.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "In the food chain pond weed → tadpole → fish → kingfisher, which living thing gets its energy directly from the Sun?",
			Options: []string{"Tadpole", "Pond weed", "Fish", "Kingfisher"},
			answer:  "B",
			why:     "Only the producer can use sunlight to make food. The animals get energy by eating.",
		},
		{
			Text:    "Floating plants grow until they cover the whole surface of a pond. Why do many of the plants under the water die?",
			Options: []string{"They do not get enough light.", "They get too much light.", "They have no water.", "They are eaten by the floating plants."},
			answer:  "A",
			why:     "The floating plants block the light, so the plants below cannot make enough food.",
		},
		{
			Text:    "Some lizards can drop off their tail when a predator grabs it. How does this help the lizard?",
			Options: []string{"It can make food with its tail.", "It can attract more predators.", "It can become a different animal.", "It can escape while the predator holds the tail."},
			answer:  "D",
			why:     "The lizard loses its tail but stays alive. The tail usually grows back later.",
		},
		{
			Text:    "What is the main purpose of setting up nature reserves?",
			Options: []string{"To build more factories", "To cut down trees more easily", "To protect plants and animals in their habitats", "To keep all animals in cages"},
			answer:  "C",
			why:     "Protecting habitats helps different living things to survive. This is a form of conservation.",
		},
		{
			Text:    "Zebras move around in large groups. How does this help them?",
			Options: []string{"There are more eyes to look out for predators.", "They can make food together.", "Each zebra needs less water.", "The lions cannot smell any of them."},
			answer:  "A",
			why:     "When one zebra notices danger, the others can run too. This is a behavioural adaptation.",
		},
		{
			Text:    "A camel has long, thick eyelashes. How do they help it to live in a sandy desert?",
			Options: []string{"They keep sand out of its eyes.", "They store water for it.", "They help it to run faster.", "They let it see in the dark."},
			answer:  "A",
			why:     "Strong desert winds blow sand around, and the eyelashes protect the camel's eyes.",
		},
		{
			Text:    "A forest had 20 deer. In one year, 8 deer were born, 5 died and 3 moved away. How many deer were there at the end of the year?",
			Options: []string{"12", "20", "25", "36"},
			answer:  "B",
			why:     "20 + 8 - 5 - 3 = 20, so the population stayed the same.",
		},
		{
			Text:    "A pile of fallen leaves on moist soil becomes smaller over several months, although nobody removes any leaves. Why?",
			Options: []string{"Decomposers break down the leaves.", "The leaves make their own food.", "The leaves change back into a tree.", "The leaves are carried up by sunlight."},
			answer:  "A",
			why:     "Bacteria, fungi and other small living things feed on the dead leaves.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "Dan shows that a water plant in a beaker gives off bubbles in the light. He sets up the same beaker of water in the light without a plant. Why?",
			Options: []string{"To show that the bubbles come from the plant", "To give the first plant more water", "To make the light brighter", "To help the beaker make oxygen"},
			answer:  "A",
			why:     "If there are no bubbles without the plant, the bubbles in the first beaker must come from the plant.",
		},
		{
			Text:    "On a bright day, a green plant gives out more oxygen than it uses. Why?",
			Options: []string{"Respiration stops in the day.", "Photosynthesis uses up oxygen.", "Photosynthesis makes more oxygen than respiration uses.", "The plant breathes out through its roots only."},
			answer:  "C",
			why:     "Both processes happen in the day, but photosynthesis is faster in bright light.",
		},
		{
			Text:    "Thick smoke and dust from a huge volcano block most of the sunlight for many months. What will most likely happen to the animals that eat plants?",
			Options: []string{"They will grow faster because it is dark.", "They will start to make their own food.", "They will not be affected.", "Many will die because there are fewer plants to eat."},
			answer:  "D",
			why:     "Without enough light, plants cannot make food and many die. The animals then have less to eat.",
		},
		{
			Text:    "How do the water and carbon dioxide needed for photosynthesis enter a land plant?",
			Options: []string{"Water through the flowers and carbon dioxide through the roots", "Both through the flowers", "Water through the roots and carbon dioxide through the leaves", "Both through the fruits"},
			answer:  "C",
			why:     "Roots take in water from the soil. Carbon dioxide enters through tiny openings on the leaves.",
		},
		{
			Text:    "What is the same about how plants and animals get energy?",
			Options: []string{"Both release energy from food by respiration.", "Both make their own food from light.", "Both eat other living things.", "Both take in food from the soil."},
			answer:  "A",
			why:     "Plants make their food and animals eat theirs, but both release energy from it in the same way.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "The spring in a toy launcher is pressed down by 1 cm, 2 cm and 3 cm. The same toy car is launched 20 cm, 40 cm and 60 cm. Why does the car go furthest with 3 cm?",
			Options: []string{"The spring stores the least potential energy.", "The car has the most mass.", "The floor has the most friction.", "The spring stores the most potential energy."},
			answer:  "D",
			why:     "The more the spring is pressed, the more potential energy it has to change into kinetic energy.",
		},
		{
			Text:    "In some power stations, coal is burned to boil water. The steam turns a machine that produces electricity. Which shows the main energy changes?",
			Options: []string{"Electrical → kinetic → heat → potential", "Light → sound → kinetic → electrical", "Kinetic → potential → heat → light", "Potential → heat → kinetic → electrical"},
			answer:  "D",
			why:     "Coal stores potential energy. Burning it gives heat, the steam turns the machine, and the machine produces electricity.",
		},
		{
			Text:    "A campfire is made with wood from a fallen tree. How did the energy in the wood get there?",
			Options: []string{"The tree took in heat from other campfires.", "The tree took in electrical energy from the soil.", "The tree used light from the Sun to make food.", "The wood made energy after the tree fell."},
			answer:  "C",
			why:     "The tree stored some of this energy as it grew. Burning the wood releases it as heat and light.",
		},
		{
			Text:    "Which object is not matched correctly with its main useful energy change?",
			Options: []string{"Washing machine: electrical energy → kinetic energy", "Electric iron: electrical energy → sound energy", "Table lamp: electrical energy → light energy", "Toaster: electrical energy → heat energy"},
			answer:  "B",
			why:     "An electric iron is used to change electrical energy into heat energy.",
		},
		{
			Text:    "A child slides down a slide and her legs feel warm. What is the main energy change?",
			Options: []string{"Kinetic energy → potential energy and light energy", "Heat energy → potential energy", "Electrical energy → kinetic energy and heat energy", "Potential energy → kinetic energy and heat energy"},
			answer:  "D",
			why:     "She moves down from a height, so potential energy changes into kinetic energy. Friction changes some energy into heat.",
		},
	}},
}
