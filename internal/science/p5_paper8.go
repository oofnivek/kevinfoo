package science

// p5Paper8 is P5 Science Paper 8. Options are A to D in order.
var p5Paper8 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "The stigma of a flower is removed before any pollen reaches it. Why will the flower not form a fruit?",
			Options: []string{"The petals can no longer make food.", "Pollen has no place to land, so fertilisation cannot happen.", "The anthers will stop making pollen.", "The flower will form spores instead."},
			answer:  "B",
			why:     "Pollen must land on the stigma before the egg cell in the ovule can be fertilised.",
		},
		{
			Text:    "Four types of fruit were put in sea water to see how long they floated. P floated for 1 hour, Q for 5 hours, R for 30 hours and S for 200 hours. Which is most likely to be carried to a faraway island by the sea?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "D",
			why:     "A fruit must float for a long time to be carried far by the sea.",
		},
		{
			Text:    "Squirrels bury nuts in many places and forget some of them. How does this help the trees?",
			Options: []string{"The squirrels pollinate the flowers.", "The nuts are turned into leaves.", "The seeds are carried away and can grow in new places.", "The trees get their food from the squirrels."},
			answer:  "C",
			why:     "The squirrels disperse the seeds, and those that are forgotten may germinate.",
		},
		{
			Text:    "Pollen from a hibiscus flower lands on the stigma of a papaya flower. No seeds form from this pollen. Why?",
			Options: []string{"The pollen has too much water.", "The pollen is from a different kind of plant.", "The papaya flower is not a living thing.", "Pollen never lands on a stigma."},
			answer:  "B",
			why:     "To form seeds, a flower usually needs pollen from the same kind of plant.",
		},
		{
			Text:    "Mei wants to find out if the mass of a winged fruit affects how far it travels. Which of these should she keep the same?",
			Options: []string{"The mass of the fruits", "The distance the fruits travel", "The height from which the fruits are dropped", "The results for each fruit"},
			answer:  "C",
			why:     "She changes only the mass and measures the distance. The height must be the same for a fair test.",
		},
		{
			Text:    "Which living thing is made up of only one cell?",
			Options: []string{"A bacterium", "An ant", "A fern", "A frog"},
			answer:  "A",
			why:     "A bacterium has just one cell. Ants, ferns and frogs are made of many cells.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "Two open fish tanks hold the same amount of water. One is then covered with a clear lid. After a week, the water level has dropped much more in the uncovered tank. Why?",
			Options: []string{"Water froze in the uncovered tank.", "Water vapour escaped into the air from the uncovered tank.", "The lid added new water to the covered tank.", "Water in the covered tank did not evaporate at all."},
			answer:  "B",
			why:     "In the covered tank, the vapour is trapped. Most of it condenses on the lid and drips back.",
		},
		{
			Text:    "Most of the Earth's surface is covered with water. Why must we still save fresh water?",
			Options: []string{"Most of the water is boiling.", "Most of the water is salty sea water.", "Most of the water is in plants.", "Fresh water is harmful to us."},
			answer:  "B",
			why:     "Only a small part of the Earth's water is fresh water that we can use easily.",
		},
		{
			Text:    "A cup holds a mixture of ice and water that has been stirred well. About what is its temperature?",
			Options: []string{"0°C", "25°C", "37°C", "100°C"},
			answer:  "A",
			why:     "Ice and water can stay together at 0°C. The temperature stays at 0°C until all the ice melts.",
		},
		{
			Text:    "One day, the sea gets much more heat from the Sun than usual. What is the most likely effect on the water cycle?",
			Options: []string{"More water evaporates from the sea.", "Less water evaporates from the sea.", "The sea water condenses into ice.", "The sea stops being part of the water cycle."},
			answer:  "A",
			why:     "A higher temperature speeds up evaporation.",
		},
		{
			Text:    "Which is the best way for a factory to prevent water pollution?",
			Options: []string{"Release the waste water at night", "Release the waste water into a drain", "Clean the waste water before releasing it", "Add colour to the waste water"},
			answer:  "C",
			why:     "Removing the harmful substances first protects rivers and the living things in them.",
		},
		{
			Text:    "These uncovered dishes hold the same amount of water at the same temperature. P is a small dish with a fan, Q is a small dish with no fan and R is a large, wide dish with no fan. Which two should be compared to find out how the exposed surface area affects evaporation?",
			Options: []string{"P and Q", "P and R", "None of them can be compared", "Q and R"},
			answer:  "D",
			why:     "Q and R differ only in the size of the water surface. P also has wind.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "All the leaves of a plant are removed. Which part of its transport system is affected first?",
			Options: []string{"The water-carrying tubes, because the soil becomes dry", "The food-carrying tubes, because no new food is being made", "The blood vessels, because the heart stops", "The food-carrying tubes, because the soil stops giving food"},
			answer:  "B",
			why:     "Leaves make most of the food. Without them, there is little new food to carry to the other parts.",
		},
		{
			Text:    "The soil in a pot is flooded with water for many days. The roots start to die. What is the most likely reason?",
			Options: []string{"The roots cannot get enough oxygen.", "The roots get too much light.", "The roots have no water.", "The roots make too much food."},
			answer:  "A",
			why:     "Water fills the air spaces in the soil, so there is not enough air for the roots.",
		},
		{
			Text:    "How is transport in plants different from transport in humans?",
			Options: []string{"Plants carry food and water in blood.", "Plants carry food and water in separate types of tubes.", "Humans carry digested food in water-carrying tubes.", "Humans have no tubes to carry substances."},
			answer:  "B",
			why:     "In humans, the blood carries digested food, oxygen and carbon dioxide together in blood vessels.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "System X takes in oxygen. System Y carries oxygen and digested food around the body. System Z breaks down food. What are X, Y and Z?",
			Options: []string{"X is circulatory, Y is respiratory and Z is digestive.", "X is digestive, Y is circulatory and Z is respiratory.", "X is respiratory, Y is circulatory and Z is digestive.", "X is respiratory, Y is digestive and Z is circulatory."},
			answer:  "C",
			why:     "The three systems work together so that all parts of the body get oxygen and digested food.",
		},
		{
			Text:    "What do humans and fish have in common when they breathe?",
			Options: []string{"Both use lungs.", "Both take in oxygen from the air through the nose.", "Both take in oxygen and give out carbon dioxide.", "Both take in carbon dioxide and give out oxygen."},
			answer:  "C",
			why:     "Humans use lungs and fish use gills, but both exchange the same gases.",
		},
		{
			Text:    "Which habit helps to keep our heart and lungs healthy?",
			Options: []string{"Exercising regularly", "Smoking", "Sitting still all day", "Sleeping very little"},
			answer:  "A",
			why:     "Regular exercise keeps the heart and lungs strong. Smoking harms both of them.",
		},
		{
			Text:    "If the heart stops beating, the brain and other organs soon stop working. Why?",
			Options: []string{"Food can no longer enter the mouth.", "The bones can no longer support them.", "They receive too much blood.", "Blood no longer brings them oxygen."},
			answer:  "D",
			why:     "Every organ needs the oxygen and digested food that blood brings.",
		},
		{
			Text:    "A doctor can feel a regular beat, called a pulse, at your wrist. What causes it?",
			Options: []string{"The heart pumping blood through the blood vessels", "Air moving through the windpipe", "Food moving through the intestines", "The bones moving in the wrist"},
			answer:  "A",
			why:     "Each heartbeat pushes blood along the blood vessels, and we can feel this at the wrist.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "An iron nail covered with thick paint is placed in the gap of a circuit. The bulb does not light up. After the paint is scraped off, the bulb lights up. Why?",
			Options: []string{"The paint is a better conductor than iron.", "Iron becomes a conductor only when it is scratched.", "The paint makes the current larger.", "The paint is an insulator."},
			answer:  "D",
			why:     "The paint kept the wires from touching the iron. Without the paint, current can flow through the nail.",
		},
		{
			Text:    "A small bulb is meant for one battery. It is connected to six batteries in series, and it lights up very brightly and then goes out. Why?",
			Options: []string{"The current was too small to light the bulb.", "The batteries turned into insulators.", "The switch opened by itself.", "The current was too large and the bulb blew."},
			answer:  "D",
			why:     "Too large a current overheats the thin wire in the bulb until it breaks.",
		},
		{
			Text:    "A torch is left on for many hours. Its light becomes dimmer and then goes out. The bulb is still good. Why?",
			Options: []string{"The wires have become too long.", "The energy stored in the battery has been used up.", "The switch has changed into plastic.", "The bulb has too much energy."},
			answer:  "B",
			why:     "The battery supplies the energy. When little is left, the current is too small to light the bulb.",
		},
		{
			Text:    "A doorbell rings only while its button is being pressed. What does pressing the button do?",
			Options: []string{"It opens the circuit.", "It removes the battery.", "It closes the circuit.", "It turns the wires into insulators."},
			answer:  "C",
			why:     "The button is a switch. Pressing it closes the gap, so current flows and the bell rings.",
		},
		{
			Text:    "Two strings of lights are connected in parallel to a battery. The bulbs in each string are in series. One bulb in string 1 blows. What happens?",
			Options: []string{"Only the blown bulb goes out.", "Both strings go out.", "String 1 stays lit and string 2 goes out.", "All of string 1 goes out and string 2 stays lit."},
			answer:  "D",
			why:     "The blown bulb breaks the only path in string 1. String 2 has its own path to the battery.",
		},
	}},
}
