package science

// p6Paper5 is P6 Science Paper 5. Options are A to D in order.
var p6Paper5 = []Topic{
	{Name: "Forces", Questions: []Question{
		{
			Text:    "Why is it dangerous to ride a bicycle with worn, smooth tyres on a wet road?",
			Options: []string{"There is more friction, so the tyres may stick.", "The bicycle has no weight on a wet road.", "There is less friction, so the tyres may slip.", "The tyres become magnetic when they are wet."},
			answer:  "C",
			why:     "The grooves on good tyres help them to grip the road. Smooth tyres grip poorly, especially in the rain.",
		},
		{
			Text:    "A very heavy load is hung on a spring. After the load is removed, the spring stays much longer than it was at the start. Why?",
			Options: []string{"The spring lost all its mass.", "Gravity stopped pulling on the spring.", "The spring was stretched too much.", "The spring became a solid."},
			answer:  "C",
			why:     "A spring that is stretched too far cannot return to its original length.",
		},
		{
			Text:    "A ring magnet floats above another ring magnet on a wooden rod. Which two forces keep the top ring from moving up or down?",
			Options: []string{"A downward magnetic force and an upward gravitational force", "An upward magnetic force and a downward gravitational force", "An upward frictional force and an upward gravitational force", "An elastic spring force and a downward magnetic force"},
			answer:  "B",
			why:     "The bottom magnet pushes the ring up and gravity pulls it down. These two forces balance.",
		},
		{
			Text:    "A supermarket trolley is rolling forward. Dad pushes it from the front, against its movement. What will happen to the trolley at first?",
			Options: []string{"It will speed up.", "It will slow down.", "It will become heavier.", "It will not be affected."},
			answer:  "B",
			why:     "A force against the direction of movement slows an object down.",
		},
		{
			Text:    "An apple is hanging from a tree and is not moving. Is gravitational force acting on it?",
			Options: []string{"Yes, gravity acts on it all the time.", "No, gravity acts only on falling objects.", "No, gravity acts only on objects on the ground.", "Yes, but only when the wind blows."},
			answer:  "A",
			why:     "The stalk holds the apple up. Gravity is still pulling it down.",
		},
		{
			Text:    "Why does water flow down a water slide in a swimming complex?",
			Options: []string{"The water increases friction, so people stop halfway.", "The water reduces friction, so people slide down easily.", "The water pulls people up the slide.", "The water removes the weight of the people."},
			answer:  "B",
			why:     "The layer of water between the person and the slide reduces friction.",
		},
		{
			Text:    "A child jumps on a trampoline and the springs around it stretch. What do the stretched springs do next?",
			Options: []string{"They stay stretched forever.", "They pull the child down to the ground.", "They turn gravity off.", "They pull back and help to push the child up."},
			answer:  "D",
			why:     "The stretched springs return to their original length, which lifts the trampoline sheet and the child.",
		},
	}},
	{Name: "Interactions in the environment", Questions: []Question{
		{
			Text:    "In the food chain leaf → caterpillar → bird → cat, which animal is both a predator and a prey?",
			Options: []string{"Leaf", "Bird", "Caterpillar", "Cat"},
			answer:  "B",
			why:     "The bird eats the caterpillar, so it is a predator. It is eaten by the cat, so it is also a prey.",
		},
		{
			Text:    "Some mangrove trees have roots that stick up out of the mud. How do these roots help the trees?",
			Options: []string{"They catch fish.", "They take in air.", "They make flowers.", "They keep light away from the leaves."},
			answer:  "B",
			why:     "There is very little air in waterlogged mud, so these roots take in air from above it.",
		},
		{
			Text:    "Some fruits have tiny hooks that cling to the fur of animals. Why are the hooks a structural adaptation?",
			Options: []string{"They are a part of the fruit that helps its seeds to be carried away.", "They are an action that the fruit learns to do.", "They help the fruit to make food in the dark.", "They help the animal to run faster."},
			answer:  "A",
			why:     "A structural adaptation is a body part that helps a living thing to survive or reproduce. The hooks help to spread the seeds.",
		},
		{
			Text:    "Which action helps most to reduce air pollution from vehicles?",
			Options: []string{"Leaving a car's engine running while parked", "Using two cars instead of one", "Driving a short distance instead of walking", "Taking the bus or train instead of driving a car alone"},
			answer:  "D",
			why:     "One bus or train carries many people, so fewer vehicles burn fuel.",
		},
		{
			Text:    "A male peacock spreads its large, colourful tail feathers. How does this help it to reproduce?",
			Options: []string{"It helps to hide the eggs.", "It helps it to find water.", "It attracts a mate.", "It scares away all female peacocks."},
			answer:  "C",
			why:     "Attracting a mate is needed for the animals to produce young.",
		},
		{
			Text:    "A new type of fish is released into a lake. It eats the same food as the fish already living there. What is the most likely effect on the fish already there?",
			Options: []string{"They will have less food.", "They will have more food.", "They will become producers.", "They will stop needing food."},
			answer:  "A",
			why:     "Both types of fish compete for the same food, so there is less for each.",
		},
		{
			Text:    "On an island, foxes eat rabbits. One year there are many more rabbits than usual. What will most likely happen to the number of foxes after some time?",
			Options: []string{"It will decrease, because the foxes have more food.", "It will become zero at once.", "It will increase, because the foxes eat grass.", "It will increase, because the foxes have more food."},
			answer:  "D",
			why:     "With more food, more foxes can survive and have young.",
		},
		{
			Text:    "How does recycling paper help to conserve the environment?",
			Options: []string{"More trees need to be cut down.", "Fewer trees need to be cut down.", "Paper turns back into living trees.", "No energy is ever needed to make paper."},
			answer:  "B",
			why:     "Paper is made from trees. Using old paper again means fewer new trees are needed.",
		},
	}},
	{Name: "Photosynthesis", Questions: []Question{
		{
			Text:    "A gas collected from a water plant in bright light makes a glowing splint burst into flame. What is the gas?",
			Options: []string{"Carbon dioxide", "Nitrogen", "Water vapour", "Oxygen"},
			answer:  "D",
			why:     "Oxygen helps things to burn. The plant gives out oxygen during photosynthesis.",
		},
		{
			Text:    "Some farmers add a little more carbon dioxide to the air in a bright greenhouse. Why?",
			Options: []string{"To help the plants make food faster", "To stop the plants from making food", "To help the plants see better", "To stop the plants from taking in water"},
			answer:  "A",
			why:     "Plants use carbon dioxide in photosynthesis. More of it can help them to make more food and grow faster.",
		},
		{
			Text:    "Which shows what happens in photosynthesis?",
			Options: []string{"Water + carbon dioxide → sugar + oxygen, using light", "Sugar + oxygen → water + carbon dioxide, using light", "Water + oxygen → sugar + carbon dioxide, using soil", "Sugar + carbon dioxide → water + oxygen, using soil"},
			answer:  "A",
			why:     "The plant takes in water and carbon dioxide and uses light energy to make sugar and oxygen.",
		},
		{
			Text:    "Why can a mushroom not carry out photosynthesis even in bright light?",
			Options: []string{"It does not need energy.", "It does not have chlorophyll.", "It has too many leaves.", "It has no living parts."},
			answer:  "B",
			why:     "Without chlorophyll, it cannot trap light to make food. It gets food from dead or living matter.",
		},
		{
			Text:    "It is dark at night. Where does a plant get its energy from at night?",
			Options: []string{"From light stored in the soil", "From moonlight only", "From food that it made earlier in the light", "From the carbon dioxide in the air"},
			answer:  "C",
			why:     "The plant releases energy from its stored food by respiration.",
		},
	}},
	{Name: "Energy conversion", Questions: []Question{
		{
			Text:    "A wind-up toy car moves after its key is turned and let go. What is the main energy change when it moves?",
			Options: []string{"Potential energy in the spring → kinetic energy", "Electrical energy → kinetic energy", "Light energy → potential energy", "Kinetic energy → light energy"},
			answer:  "A",
			why:     "Turning the key winds up a spring, which stores potential energy.",
		},
		{
			Text:    "Which energy changes take place when a hair dryer is used?",
			Options: []string{"Heat energy → electrical energy and light energy", "Sound energy → kinetic energy and electrical energy", "Electrical energy → heat energy, kinetic energy and sound energy", "Kinetic energy → electrical energy only"},
			answer:  "C",
			why:     "The hair dryer blows out hot air and makes a noise.",
		},
		{
			Text:    "Nora walks up the stairs to the fifth floor. What happens to the potential energy stored in the food she ate?",
			Options: []string{"It all changes into light energy.", "It is not used at all.", "Some of it changes into kinetic energy and heat energy.", "It all changes into electrical energy."},
			answer:  "C",
			why:     "Her body uses energy from food to move. It also becomes warmer, and she gains potential energy as she goes up.",
		},
		{
			Text:    "Wind can be used to produce electricity. How does the Sun help to cause wind?",
			Options: []string{"It pulls the air with magnetic force.", "It shines only when there is wind.", "It cools the air at night with its light.", "It heats the air unevenly, and this makes air move."},
			answer:  "D",
			why:     "Warm air rises and cooler air moves in to take its place. This moving air is wind.",
		},
		{
			Text:    "A ball hangs on a string and swings from side to side. At which point does it have the most kinetic energy?",
			Options: []string{"At the highest point on the left", "At the highest point on the right", "It has the same kinetic energy everywhere", "At the lowest point of its swing"},
			answer:  "D",
			why:     "It moves fastest at the lowest point, where the most potential energy has changed into kinetic energy.",
		},
	}},
}
