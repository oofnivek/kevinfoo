package science

// p5Paper7 is P5 Science Paper 7. Options are A to D in order.
var p5Paper7 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "Some seeds in bird droppings can still grow into new plants. Why were they not destroyed inside the bird?",
			Options: []string{"They were fertilised again inside the bird.", "The bird does not have a stomach.", "Their hard seed coats were not digested.", "They changed into spores."},
			answer:  "C",
			why:     "A hard seed coat protects the seed as it passes through the bird's digestive system.",
		},
		{
			Text:    "Some small fruits have a tuft of fine hairs like a parachute. How do the hairs help to disperse the fruit?",
			Options: []string{"They make it heavy, so it falls quickly.", "They make it taste sweet, so animals eat it.", "They make it waterproof, so it sinks.", "They make it fall slowly, so the wind can carry it far."},
			answer:  "D",
			why:     "The longer the fruit stays in the air, the further the wind can carry it.",
		},
		{
			Text:    "One large tree produces thousands of seeds each year. Why is this useful?",
			Options: []string{"All the seeds will become trees.", "The seeds give the tree light.", "It is more likely that some will grow into adult plants.", "The tree does not have to be pollinated."},
			answer:  "C",
			why:     "Many seeds are eaten or land in unsuitable places, so a large number improves the chances.",
		},
		{
			Text:    "Flower P is small and dull, has no smell and makes a lot of light pollen. Flower Q is large and colourful and has nectar. How are they most likely pollinated?",
			Options: []string{"P by animals and Q by wind", "P by wind and Q by animals", "Both by wind", "Both by water"},
			answer:  "B",
			why:     "Light pollen is easily blown by the wind. Bright petals and nectar attract animals.",
		},
		{
			Text:    "Which part of a flower develops into a seed after fertilisation?",
			Options: []string{"Stigma", "Anther", "Petal", "Ovule"},
			answer:  "D",
			why:     "Each fertilised ovule becomes a seed. The ovary around the ovules becomes the fruit.",
		},
		{
			Text:    "What is the correct order of these events in human reproduction?",
			Options: []string{"Baby develops in the womb, sperm fuses with egg, egg leaves the ovary", "Egg leaves the ovary, sperm fuses with egg, baby develops in the womb", "Sperm fuses with egg, egg leaves the ovary, baby develops in the womb", "Egg leaves the ovary, baby develops in the womb, sperm fuses with egg"},
			answer:  "B",
			why:     "The egg must be released and fertilised before it can develop into a baby.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "Some ice is heated slowly. Its temperature is -5°C at the start, 0°C after 2 minutes, still 0°C after 4 minutes and 10°C after 8 minutes. What is most likely in the container at 4 minutes?",
			Options: []string{"Only steam", "Only ice that has not started to melt", "Nothing, because it has all evaporated", "A mixture of ice and water"},
			answer:  "D",
			why:     "The temperature stays at 0°C while ice is melting, so there is both ice and water.",
		},
		{
			Text:    "Why should we not throw rubbish into drains?",
			Options: []string{"It makes the rain fall faster.", "It makes the drains produce clean water.", "It can be washed into rivers and pollute the water.", "It turns the river water into ice."},
			answer:  "C",
			why:     "Many drains lead to rivers and reservoirs, so rubbish can pollute water that we use.",
		},
		{
			Text:    "What is the same about ice, water and steam?",
			Options: []string{"They all have a fixed shape.", "They are all water.", "They are all at the same temperature.", "They can all be compressed easily."},
			answer:  "B",
			why:     "They are the solid, liquid and gas states of the same substance.",
		},
		{
			Text:    "The same amount of water is put into four uncovered dishes in the same room. P is a small dish with no fan. Q is a small dish with a fan. R is a large, wide dish with no fan. S is a large, wide dish with a fan. Which dish dries up first?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "D",
			why:     "S has both a larger exposed surface and more wind, so its water evaporates the fastest.",
		},
		{
			Text:    "A hot pot of soup is covered with a lid, and droplets form under the lid. Which action would make droplets form faster?",
			Options: []string{"Putting ice on top of the lid", "Heating the lid", "Removing the lid", "Wrapping the lid in a hot towel"},
			answer:  "A",
			why:     "A colder lid takes heat away from the water vapour faster, so it condenses faster.",
		},
		{
			Text:    "Which change happens when steam loses heat and becomes water?",
			Options: []string{"Condensation", "Evaporation", "Melting", "Freezing"},
			answer:  "A",
			why:     "Condensation is the change from a gas to a liquid when heat is lost.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "A ripe watermelon has a lot of water and sugar in it. How did they get into the fruit?",
			Options: []string{"Both came in from the air through the skin of the fruit.", "Both were carried up from the soil in the food-carrying tubes.", "Sugar came in the water-carrying tubes and water in the food-carrying tubes.", "Water came in the water-carrying tubes and sugar in the food-carrying tubes."},
			answer:  "D",
			why:     "Water is carried from the roots and sugar, which is food, is carried from the leaves. Each has its own type of tube.",
		},
		{
			Text:    "A leafy stalk stands in red water. After a few hours, thin red lines can be seen in its leaves. What does this show?",
			Options: []string{"Water-carrying tubes continue from the stem into the leaves.", "Leaves make red food.", "Food-carrying tubes take in red light.", "Water moves only as far as the stem."},
			answer:  "A",
			why:     "The red lines are the water-carrying tubes in the leaves, stained by the coloured water.",
		},
		{
			Text:    "A plant is kept in a dark room all night. What happens to the gases around it?",
			Options: []string{"It takes in carbon dioxide and gives out oxygen.", "It takes in oxygen and gives out carbon dioxide.", "It takes in nitrogen and gives out light.", "It does not take in or give out any gas."},
			answer:  "B",
			why:     "In the dark the plant cannot make food, but it still takes in oxygen and gives out carbon dioxide to stay alive.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "On a very high mountain, there is less oxygen in each breath. How does a climber's body get enough oxygen?",
			Options: []string{"By breathing faster", "By breathing more slowly", "By making the heart stop", "By digesting more water"},
			answer:  "A",
			why:     "Taking more breaths each minute helps to bring in more oxygen.",
		},
		{
			Text:    "Which of these is not part of the circulatory system?",
			Options: []string{"Heart", "Blood", "Windpipe", "Blood vessels"},
			answer:  "C",
			why:     "The windpipe is part of the respiratory system. It carries air to and from the lungs.",
		},
		{
			Text:    "In a model, a balloon hangs inside a plastic bottle. When the rubber sheet at the bottom of the bottle is pulled down, air enters the balloon. Which part of the body does the balloon stand for?",
			Options: []string{"A lung", "The heart", "The stomach", "The nose"},
			answer:  "A",
			why:     "The balloon fills with air and gets bigger, like a lung when we breathe in.",
		},
		{
			Text:    "A burning candle goes out sooner in a jar of breathed-out air than in the same jar of fresh air. What is the best explanation?",
			Options: []string{"Breathed-out air has more oxygen.", "Breathed-out air has no gases.", "Breathed-out air has less oxygen.", "Fresh air has no oxygen."},
			answer:  "C",
			why:     "A candle needs oxygen to burn. Our body has taken some of the oxygen from breathed-out air.",
		},
		{
			Text:    "Some time after a meal, which is true of the blood leaving the small intestine compared with the blood entering it?",
			Options: []string{"It has more digested food.", "It has more undigested food.", "It has no carbon dioxide.", "It has more oxygen."},
			answer:  "A",
			why:     "Digested food passes through the wall of the small intestine into the blood.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "A new torch does not light up. A thin plastic strip is found between the battery and the metal contact. Why does the torch work after the strip is removed?",
			Options: []string{"The plastic was an insulator that stopped the current.", "The plastic was a conductor that used up the current.", "The plastic was a battery facing the wrong way.", "The plastic was making the bulb too bright."},
			answer:  "A",
			why:     "Removing the strip lets the battery touch the metal, so the circuit can be completed.",
		},
		{
			Text:    "Which object, placed in the gap of a circuit, acts like an open switch?",
			Options: []string{"A steel key", "A copper coin", "An iron nail", "A glass rod"},
			answer:  "D",
			why:     "Glass is an insulator, so no current flows. The metal objects let current flow, like a closed switch.",
		},
		{
			Text:    "A bulb in a simple circuit does not light up. How can Dan find out if the bulb is the problem?",
			Options: []string{"Add another switch that is open", "Replace it with a bulb that he knows works", "Remove the battery", "Paint the bulb a new colour"},
			answer:  "B",
			why:     "If the new bulb lights up, the old bulb was the problem.",
		},
		{
			Text:    "Two identical bulbs can be connected to a battery in series or in parallel. In which way are the bulbs brighter?",
			Options: []string{"In series", "Both ways are equally bright", "In parallel", "Neither way can light the bulbs"},
			answer:  "C",
			why:     "In series, the current is smaller because it must pass through both bulbs. In parallel, each bulb has its own path.",
		},
		{
			Text:    "A circuit has one battery and three bulbs in series. All three are dim. How can the bulbs be made brighter?",
			Options: []string{"Add another bulb in series", "Add another battery in series, facing the correct way", "Open the switch", "Replace a wire with string"},
			answer:  "B",
			why:     "Another battery makes the current larger. Adding a bulb in series would make it smaller.",
		},
	}},
}
