package science

// p6Paper2 is P6 Science Paper 2. Options are A to D in order.
var p6Paper2 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "A ball is resting on the grass. Ravi kicks it and it rolls away. What did the force of the kick do?",
			Options: []string{"It stopped a moving object.", "It made the ball lighter.", "It removed all the friction.", "It made a stationary object move."},
			answer:  "D",
			why:     "The ball was not moving before the kick. The force started its movement.",
		},
		{
			Text:    "A door hinge is hard to turn. After some oil is put on it, it turns easily. Why?",
			Options: []string{"The oil reduces friction.", "The oil increases friction.", "The oil makes the door heavier.", "The oil removes gravity."},
			answer:  "A",
			why:     "The oil forms a smooth layer between the parts of the hinge, so there is less friction.",
		},
		{
			Text:    "Why do running shoes have grooves on their soles?",
			Options: []string{"To reduce friction with the ground", "To increase friction with the ground", "To make the runner heavier", "To stop gravity from acting"},
			answer:  "B",
			why:     "More friction gives a better grip, so the runner is less likely to slip.",
		},
		{
			Text:    "A spring is 10 cm long with no load. It is 12 cm long with a 100 g load and 14 cm long with a 200 g load. If this pattern goes on, how long will it be with a 300 g load?",
			Options: []string{"14 cm", "15 cm", "16 cm", "18 cm"},
			answer:  "C",
			why:     "The spring gets 2 cm longer for every 100 g added. 14 cm + 2 cm = 16 cm.",
		},
		{
			Text:    "The same toy car rolls down the same ramp onto four different level surfaces. On which surface will it travel the furthest?",
			Options: []string{"Thick carpet", "Sandpaper", "Smooth glass", "Rough concrete"},
			answer:  "C",
			why:     "Smooth glass gives the least friction, so the car slows down the least.",
		},
		{
			Text:    "A ball is thrown straight up. Why does it slow down, stop and then fall?",
			Options: []string{"The ball becomes heavier as it rises.", "Magnetic force pushes it down.", "The ball loses its weight.", "Gravitational force pulls it down."},
			answer:  "D",
			why:     "Gravity acts on the ball all the time, even while it is moving up.",
		},
		{
			Text:    "Which two forces can act on an object without touching it?",
			Options: []string{"Frictional force and magnetic force", "Gravitational force and magnetic force", "Elastic spring force and gravitational force", "Frictional force and elastic spring force"},
			answer:  "B",
			why:     "Friction and elastic spring force act only when objects are in contact.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "What do the arrows in a food chain show?",
			Options: []string{"Which living thing is the biggest", "Where each living thing sleeps", "How fast each animal can run", "How energy passes from one living thing to the next"},
			answer:  "D",
			why:     "The arrow points from the living thing that is eaten to the one that eats it.",
		},
		{
			Text:    "In the food chain rice plant → grasshopper → frog → snake, all the frogs in a field die. What will most likely happen first to the grasshoppers?",
			Options: []string{"Their number will decrease.", "They will start to eat snakes.", "Their number will increase.", "They will become producers."},
			answer:  "C",
			why:     "Fewer grasshoppers are eaten when there are no frogs.",
		},
		{
			Text:    "Which of these is a non-living factor that affects the animals in a pond?",
			Options: []string{"Temperature of the water", "Number of fish", "Number of water plants", "Number of frogs"},
			answer:  "A",
			why:     "Temperature, light and water are physical factors. Fish, plants and frogs are living things.",
		},
		{
			Text:    "How does a polar bear's thick fur help it to survive?",
			Options: []string{"It lets the bear make food.", "It reduces heat loss from its body.", "It makes the bear easier to see.", "It helps the bear to breathe under water."},
			answer:  "B",
			why:     "The Arctic is very cold. Thick fur traps air, which slows down heat loss.",
		},
		{
			Text:    "Which of these is a behavioural adaptation?",
			Options: []string{"Birds flying to a warmer place before winter", "A duck's webbed feet", "A fish's gills", "A cactus's spines"},
			answer:  "A",
			why:     "A behavioural adaptation is something an animal does. The others are body parts, which are structural adaptations.",
		},
		{
			Text:    "A large forest is cut down. What is the most likely effect on the animals living there?",
			Options: []string{"They all become producers.", "They have more places to hide.", "Many lose their homes and food.", "They no longer need food."},
			answer:  "C",
			why:     "Animals depend on the trees for shelter and food, so many must move away or die.",
		},
		{
			Text:    "What is the prey in a food chain?",
			Options: []string{"A plant that makes food", "An animal that nothing eats", "An animal that is hunted and eaten by another animal", "A living thing that breaks down dead matter"},
			answer:  "C",
			why:     "For example, when a cat catches a mouse, the mouse is the prey.",
		},
		{
			Text:    "Pupils find water lilies, tadpoles and dragonfly young in the same habitat. Which habitat is it most likely to be?",
			Options: []string{"Pond", "Dry field", "Seashore", "Desert"},
			answer:  "A",
			why:     "These organisms live in or on still, fresh water.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "Which of these is not needed by a green plant for photosynthesis?",
			Options: []string{"Water", "Light", "Oxygen", "Carbon dioxide"},
			answer:  "C",
			why:     "Oxygen is made during photosynthesis. Water, light and carbon dioxide are needed.",
		},
		{
			Text:    "Starch turns dark blue when iodine is added. Part of a leaf was covered with black paper and the plant was left in the sun. Later, only the uncovered part turned dark blue with iodine. What does this show?",
			Options: []string{"Light is not needed for the leaf to make food.", "Black paper turns starch into iodine.", "The covered part made the most food.", "Light is needed for the leaf to make food."},
			answer:  "D",
			why:     "The leaf stores some of its food as starch. The covered part got no light, so it made no food.",
		},
		{
			Text:    "A water plant gives off bubbles of oxygen. It gives off 30 bubbles a minute when a lamp is 10 cm away, 18 when it is 20 cm away and 8 when it is 30 cm away. What does this show?",
			Options: []string{"The plant makes food slower when it gets more light.", "The plant makes food faster when it gets more light.", "The lamp gives oxygen to the plant.", "The plant does not need light."},
			answer:  "B",
			why:     "A nearer lamp gives the plant more light. More bubbles show faster photosynthesis.",
		},
		{
			Text:    "How do animals get the energy they need?",
			Options: []string{"By making food from sunlight", "By taking in food from the soil", "By making sugar in their skin", "By eating plants or other animals"},
			answer:  "D",
			why:     "Animals cannot make their own food, so they get energy from the food they eat.",
		},
		{
			Text:    "Why is it good for people to have many trees in a city?",
			Options: []string{"Trees take in oxygen only and give out smoke.", "Trees make the Sun shine for longer.", "Trees stop all the rain.", "Trees take in carbon dioxide and give out oxygen in the light."},
			answer:  "D",
			why:     "During photosynthesis, trees use carbon dioxide and give out oxygen that we need.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "Jay pulls back a rubber band. Which form of energy is stored in the stretched rubber band?",
			Options: []string{"Potential energy", "Sound energy", "Light energy", "Electrical energy"},
			answer:  "A",
			why:     "Stretching the band stores potential energy, which can change into kinetic energy when it is let go.",
		},
		{
			Text:    "What energy change takes place in a solar cell?",
			Options: []string{"Electrical energy → light energy", "Light energy → electrical energy", "Sound energy → electrical energy", "Kinetic energy → light energy"},
			answer:  "B",
			why:     "A solar cell uses sunlight to produce electricity.",
		},
		{
			Text:    "A roller coaster car rolls along a track without being pushed. At which point does it have the most potential energy?",
			Options: []string{"At the top of the highest hill", "At the bottom of the first hill", "Halfway down the highest hill", "On the lowest part of the track"},
			answer:  "A",
			why:     "The higher the car is, the more potential energy it has.",
		},
		{
			Text:    "In which form is energy stored in the food that we eat?",
			Options: []string{"Kinetic energy", "Potential energy", "Sound energy", "Light energy"},
			answer:  "B",
			why:     "The energy stored in food is potential energy. Our body changes it into other forms.",
		},
		{
			Text:    "An electric bulb is used to light a room, but it also becomes hot. What does this show?",
			Options: []string{"Some electrical energy changes into heat energy.", "The bulb makes energy from nothing.", "All the electrical energy changes into light energy.", "Heat energy changes into electrical energy."},
			answer:  "A",
			why:     "The heat is not useful here, so this energy is wasted.",
		},
	}},
}
