package science

// p5Paper6 is P5 Science Paper 6. Options are A to D in order.
var p5Paper6 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "A bean seedling grows from a seed. As the seedling grows, its thick seed leaves become smaller and shrivel. Why?",
			Options: []string{"They take in food from the soil.", "They change into roots.", "They are dispersed by the wind.", "The food in them is used by the seedling."},
			answer:  "D",
			why:     "The seed leaves store food. The young plant uses this food until it can make its own.",
		},
		{
			Text:    "Which parts of a flower usually dry up and drop off after fertilisation?",
			Options: []string{"Ovary", "Ovules", "Petals", "Seeds"},
			answer:  "C",
			why:     "The petals are no longer needed. The ovary becomes the fruit and the ovules become the seeds.",
		},
		{
			Text:    "Which must happen before a baby can start to develop in the womb?",
			Options: []string{"The mother must have had another baby.", "The egg must turn into a sperm.", "The womb must produce a sperm.", "An egg must be fertilised by a sperm."},
			answer:  "D",
			why:     "An egg that is not fertilised cannot develop into a baby.",
		},
		{
			Text:    "Young plants of a certain tree are found along both banks of a river, and nowhere else. How are the fruits of this tree most likely dispersed?",
			Options: []string{"By water", "By wind", "By animals", "By splitting open"},
			answer:  "A",
			why:     "The river carries the floating fruits and leaves them along its banks.",
		},
		{
			Text:    "Some white, strongly scented flowers open only at night. Which animals most likely pollinate them?",
			Options: []string{"Butterflies that fly in the day", "Earthworms in the soil", "Fish in a pond", "Moths that fly at night"},
			answer:  "D",
			why:     "The smell and the white petals help animals that are active at night to find the flowers.",
		},
		{
			Text:    "Two dishes of seeds are kept warm and covered with water. One has ordinary water with air bubbled through it. The other has boiled, cooled water with a layer of oil on top to keep air out. Only the seeds in the first dish germinate. What does this show?",
			Options: []string{"Seeds need light to germinate.", "Seeds need oil to germinate.", "Seeds need air to germinate.", "Seeds do not need water to germinate."},
			answer:  "C",
			why:     "Both dishes are warm and have water. Only the air is different.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "A swimming pool is covered with a plastic sheet at night. How does the sheet reduce the loss of water?",
			Options: []string{"It makes the water boil.", "It makes the wind stronger over the water.", "It adds water to the pool.", "It leaves less water surface exposed to the air."},
			answer:  "D",
			why:     "Water evaporates from the exposed surface. Covering it slows down evaporation.",
		},
		{
			Text:    "An empty, dry metal box is cooled in a refrigerator and then taken out. Water droplets form on the outside. What does this show?",
			Options: []string{"The droplets leak through the metal.", "Metal changes into water when it is cold.", "The droplets come from the air, not from inside the box.", "The refrigerator fills the box with water."},
			answer:  "C",
			why:     "There is nothing inside the box. Water vapour from the air condensed on its cold surface.",
		},
		{
			Text:    "In a cold country, all the water in an outdoor puddle has frozen overnight. What could the temperature of the air have been?",
			Options: []string{"-5°C", "5°C", "15°C", "25°C"},
			answer:  "A",
			why:     "Water freezes at 0°C, so the air must have been colder than that for the puddle to lose enough heat.",
		},
		{
			Text:    "A layer of oil from a ship spreads over the sea. How can this harm living things under the water?",
			Options: []string{"It makes the water evaporate faster.", "It stops some air and light from entering the water.", "It adds oxygen to the water.", "It turns the sea water into fresh water."},
			answer:  "B",
			why:     "Fish need oxygen in the water, and water plants need light.",
		},
		{
			Text:    "A sealed container holds 200 g of ice. All of the ice melts. What is the mass of the water in the container?",
			Options: []string{"100 g", "180 g", "200 g", "220 g"},
			answer:  "C",
			why:     "Nothing enters or leaves the container, so the mass does not change.",
		},
		{
			Text:    "In which two changes does water gain heat?",
			Options: []string{"Freezing and condensation", "Melting and evaporation", "Melting and freezing", "Condensation and evaporation"},
			answer:  "B",
			why:     "Heat is needed to change ice into water and water into water vapour. Heat is lost in freezing and condensation.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "Coloured water rises steadily up a stem. It travels 12 cm in 4 hours. How far does it travel in 1 hour?",
			Options: []string{"3 cm", "4 cm", "8 cm", "16 cm"},
			answer:  "A",
			why:     "12 cm ÷ 4 = 3 cm.",
		},
		{
			Text:    "Which gas do plants, like animals, take in to stay alive, in the day and at night?",
			Options: []string{"Oxygen", "Nitrogen", "Helium", "Steam"},
			answer:  "A",
			why:     "All living parts of a plant need oxygen to release energy from food.",
		},
		{
			Text:    "Some insects push their mouthparts into a stem to suck out a sugary liquid. Which part of the stem do they reach?",
			Options: []string{"Water-carrying tubes", "Food-carrying tubes", "Outer bark only", "Root hairs"},
			answer:  "B",
			why:     "Sugar is food made by the leaves. It is carried in the food-carrying tubes.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "Which living thing is correctly matched with how it takes in oxygen?",
			Options: []string{"Human: gills", "Plant: lungs", "Fish: gills", "Fish: windpipe"},
			answer:  "C",
			why:     "Fish use gills, humans use lungs and plants take in gases through tiny openings on their leaves.",
		},
		{
			Text:    "Carbon dioxide is made in our muscles. What path does it take out of the body?",
			Options: []string{"Muscles, lungs, blood, nose, windpipe", "Muscles, stomach, gullet, nose, lungs", "Muscles, windpipe, blood, lungs, nose", "Muscles, blood, lungs, windpipe, nose"},
			answer:  "D",
			why:     "Blood carries the carbon dioxide to the lungs. It then leaves through the windpipe and the nose.",
		},
		{
			Text:    "How is the blood leaving a working leg muscle different from the blood entering it?",
			Options: []string{"It has more oxygen.", "It has more digested food.", "It has more carbon dioxide.", "It has no water."},
			answer:  "C",
			why:     "The muscle takes oxygen and digested food from the blood and gives carbon dioxide to it.",
		},
		{
			Text:    "Many fish in a crowded tank are gulping at the surface of the water. What is the best way to help them?",
			Options: []string{"Cover the surface with oil", "Pump air into the water", "Add more fish", "Add much more fish food"},
			answer:  "B",
			why:     "The fish are short of oxygen. Bubbling air through the water adds oxygen to it.",
		},
		{
			Text:    "Lina wants to find out how exercise affects her heartbeat. She counts her heartbeats after resting, walking and running. What should she keep the same?",
			Options: []string{"How hard she exercises", "The number of heartbeats", "Whether she walks or runs", "How long she counts her heartbeats"},
			answer:  "D",
			why:     "Counting for the same length of time makes the results fair to compare.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "A wire joins a bulb to only one end of a battery. Nothing is connected to the other end of the battery. Why does the bulb not light up?",
			Options: []string{"The circuit is not complete.", "The wire is too short.", "The current is too large.", "The bulb is too heavy."},
			answer:  "A",
			why:     "Current needs a complete path from one end of the battery, through the bulb, to the other end.",
		},
		{
			Text:    "Bulbs P and Q are connected in parallel. A switch is placed on the branch with bulb P only. What happens when this switch is opened?",
			Options: []string{"P goes out and Q stays lit.", "P stays lit and Q goes out.", "Both go out.", "Both stay lit."},
			answer:  "A",
			why:     "The switch breaks only P's path. Current can still flow through Q.",
		},
		{
			Text:    "An old bulb uses 60 units of electricity an hour. A new lamp uses 10 units an hour. How many units are saved in 5 hours by using the new lamp?",
			Options: []string{"50", "250", "300", "350"},
			answer:  "B",
			why:     "The new lamp saves 60 - 10 = 50 units an hour. 50 × 5 = 250 units.",
		},
		{
			Text:    "Circuit X has 1 battery and 1 bulb. Circuit Y has 2 batteries and 2 bulbs, all in series. All the batteries and bulbs are identical. How do the bulbs compare?",
			Options: []string{"The bulbs in Y are twice as bright.", "The bulbs in X and Y are about equally bright.", "The bulb in X does not light up.", "The bulbs in Y do not light up."},
			answer:  "B",
			why:     "In Y, the extra battery makes the current larger and the extra bulb makes it smaller, so they balance.",
		},
		{
			Text:    "A closed box has three metal points, P, Q and R, on the outside. Each pair is tested with a battery and a bulb. The bulb lights up only for the pair P and Q. Which points are joined by a wire inside the box?",
			Options: []string{"P and R", "Q and R", "P and Q", "All three"},
			answer:  "C",
			why:     "The bulb lights up only when there is a complete path, so the wire joins P and Q.",
		},
	}},
}
