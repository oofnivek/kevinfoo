package science

// p6Paper4 is P6 Science Paper 4. Options are A to D in order.
var p6Paper4 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "How do the brakes of a bicycle stop the wheels?",
			Options: []string{"The brake pads take away the weight of the bicycle.", "The brake pads make the wheels smoother.", "The brake pads press on the wheels and cause friction.", "The brake pads pull the wheels with magnetic force."},
			answer:  "C",
			why:     "Friction between the pads and the wheels slows the wheels down.",
		},
		{
			Text:    "The same block is pulled slowly across four surfaces. The force needed is 2 units on P, 8 units on Q, 5 units on R and 3 units on S. Which surface is most likely the roughest?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "B",
			why:     "The biggest force was needed on Q, so Q gave the most friction.",
		},
		{
			Text:    "A parachute opens as a skydiver falls. Why does the skydiver fall more slowly?",
			Options: []string{"The parachute removes gravity.", "The air pushes against the large parachute.", "The parachute makes the skydiver weightless.", "The Earth starts to push the skydiver up."},
			answer:  "B",
			why:     "The air acts against the movement of the parachute. Gravity is still pulling the skydiver down.",
		},
		{
			Text:    "A goalkeeper catches a ball and holds it still. What did the goalkeeper's force do?",
			Options: []string{"It stopped a moving object.", "It made a stationary object move.", "It increased the speed of the ball.", "It changed the ball into another material."},
			answer:  "A",
			why:     "The ball was moving before the catch and was still after it.",
		},
		{
			Text:    "The same load is hung on two springs that were the same length. Spring P becomes 2 cm longer and spring Q becomes 5 cm longer. What does this show?",
			Options: []string{"Q is harder to stretch than P.", "Both springs are equally hard to stretch.", "P is harder to stretch than Q.", "The load on P was heavier."},
			answer:  "C",
			why:     "The same load stretched P less, so P is the stiffer spring.",
		},
		{
			Text:    "A stone is dropped in Singapore and another is dropped in a country on the other side of the Earth. In which direction does each stone fall?",
			Options: []string{"Away from the centre of the Earth", "Towards the North Pole", "Towards the Moon", "Towards the centre of the Earth"},
			answer:  "D",
			why:     "Gravitational force pulls objects towards the centre of the Earth everywhere.",
		},
		{
			Text:    "A 5 kg bag of rice is harder to lift than a 2 kg bag. Why?",
			Options: []string{"The Earth pulls the 5 kg bag with a greater force.", "The Earth does not pull the 2 kg bag.", "The 5 kg bag is pushed up more.", "There is friction inside the 5 kg bag."},
			answer:  "A",
			why:     "An object with more mass has a greater weight, so we need a bigger force to lift it.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "A shallow pond dries up. Which is the most likely effect on the fish and the adult frogs?",
			Options: []string{"The frogs die, but the fish walk to another pond.", "Both become producers.", "Neither is affected.", "The fish die, but some frogs move to another place."},
			answer:  "D",
			why:     "Fish need water to breathe through their gills. Adult frogs can move over land to look for water.",
		},
		{
			Text:    "Eagles eat snakes. Snakes eat mice. Mice eat seeds from grass. Which food chain is correct?",
			Options: []string{"Eagle → snake → mouse → grass", "Grass → mouse → snake → eagle", "Grass → snake → mouse → eagle", "Mouse → grass → eagle → snake"},
			answer:  "B",
			why:     "The chain starts with the producer, and each arrow points to the living thing that eats.",
		},
		{
			Text:    "Some harmless flies have yellow and black stripes like a wasp. How does this help them?",
			Options: []string{"They can sting predators.", "They can make honey.", "Predators find them tastier.", "Predators avoid them because they look dangerous."},
			answer:  "D",
			why:     "Animals that have learned to avoid wasps also stay away from the flies.",
		},
		{
			Text:    "How can plastic bags thrown into the sea harm turtles?",
			Options: []string{"Turtles may eat them by mistake.", "The bags give turtles too much food energy.", "The bags turn sea water into fresh water.", "The bags make turtles lay more eggs."},
			answer:  "A",
			why:     "A floating plastic bag can look like a jellyfish. Eating it can kill the turtle.",
		},
		{
			Text:    "A small pond has 20 guppies, 5 toads and 30 water lilies, each of one kind. How many populations are named here?",
			Options: []string{"1", "3", "5", "55"},
			answer:  "B",
			why:     "Each kind of living thing forms one population: guppies, toads and water lilies.",
		},
		{
			Text:    "Many desert animals stay in their burrows in the day and come out at night. How does this help them?",
			Options: []string{"They avoid the heat of the day.", "They get more sunlight.", "They can make food at night.", "They meet more predators."},
			answer:  "A",
			why:     "It is cooler at night, so they do not lose as much water.",
		},
		{
			Text:    "How do an eagle's sharp, curved claws help it?",
			Options: []string{"They help it to catch and hold its prey.", "They help it to float.", "They help it to hear better.", "They help it to keep its eggs cool."},
			answer:  "A",
			why:     "The claws can grip a moving animal so that it cannot escape.",
		},
		{
			Text:    "How many consumers are there in this food chain: algae → prawn → fish → heron?",
			Options: []string{"1", "2", "3", "4"},
			answer:  "C",
			why:     "The algae are the producer. The prawn, fish and heron all eat other living things, so they are consumers.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "How do water plants in a bright fish tank help the fish to breathe?",
			Options: []string{"They remove all the water.", "They give out carbon dioxide only.", "They change into food for the gills.", "They give out oxygen into the water."},
			answer:  "D",
			why:     "In the light, the plants carry out photosynthesis and give out oxygen, which dissolves in the water.",
		},
		{
			Text:    "Amir wants to find out how the brightness of light affects the number of bubbles given off by a water plant. What should he keep the same?",
			Options: []string{"The brightness of the light", "The number of bubbles", "The distance of the same lamp from the plant", "The size and type of water plant"},
			answer:  "D",
			why:     "Only the light should change. A bigger plant could give off more bubbles, which would make the test unfair.",
		},
		{
			Text:    "Which process in a plant can happen only when there is light?",
			Options: []string{"Photosynthesis", "Respiration", "Taking in water", "Growth of roots"},
			answer:  "A",
			why:     "Photosynthesis needs light energy. The other processes can go on in the dark.",
		},
		{
			Text:    "Why do all living things need energy?",
			Options: []string{"To stop needing food", "To carry out life processes such as growing and moving", "To become non-living things", "To stay at exactly the same size"},
			answer:  "B",
			why:     "Living things need energy to grow, move, reproduce and stay alive.",
		},
		{
			Text:    "Three similar plants were given the same water and air for a month. The one with 2 hours of light a day gained 3 g, the one with 6 hours gained 8 g and the one with 10 hours gained 13 g. Why?",
			Options: []string{"More hours of light stopped respiration.", "Plants with less light made more food.", "Light is a type of food that plants eat.", "More hours of light let the plants make more food."},
			answer:  "D",
			why:     "The extra food made by photosynthesis was used for growth, so the plants gained more mass.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "Ben hits a drum and hears a sound. What is the main energy change when the stick hits the drum?",
			Options: []string{"Sound energy → kinetic energy", "Light energy → sound energy", "Kinetic energy → sound energy", "Electrical energy → sound energy"},
			answer:  "C",
			why:     "The moving drumstick has kinetic energy. Some of it changes into sound when it hits the drum.",
		},
		{
			Text:    "The same metal ball is dropped onto soft clay. It makes a 1 cm deep dent from a height of 20 cm and a 3 cm deep dent from 60 cm. Why is the second dent deeper?",
			Options: []string{"The ball had less potential energy at 60 cm.", "The ball had more potential energy at 60 cm.", "The ball was heavier at 60 cm.", "The clay had more energy than the ball."},
			answer:  "B",
			why:     "The higher ball had more potential energy, which changed into more kinetic energy before it hit the clay.",
		},
		{
			Text:    "What energy change takes place when a wind turbine is used to produce electricity?",
			Options: []string{"Electrical energy → kinetic energy", "Kinetic energy → electrical energy", "Light energy → electrical energy", "Sound energy → potential energy"},
			answer:  "B",
			why:     "The moving air turns the blades, and the turbine changes this kinetic energy into electrical energy.",
		},
		{
			Text:    "Coal was formed from plants that lived millions of years ago. Where did the energy stored in coal first come from?",
			Options: []string{"The Moon", "The soil", "The Sun", "The wind"},
			answer:  "C",
			why:     "The plants used light energy from the Sun to make food. Some of this energy was stored in the coal.",
		},
		{
			Text:    "A ball is dropped and bounces. Each bounce is lower than the one before. Why?",
			Options: []string{"The ball gains energy at each bounce.", "Gravity stops acting after the first bounce.", "Some energy changes into heat and sound at each bounce.", "The ball becomes heavier at each bounce."},
			answer:  "C",
			why:     "Less of the energy is left to lift the ball, so it cannot bounce as high.",
		},
	}},
}
