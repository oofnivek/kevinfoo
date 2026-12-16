package science

// p5Paper5 is P5 Science Paper 5. Options are A to D in order.
var p5Paper5 = []Topic{
	{Name: "Reproduction", Questions: []Question{
		{
			Text:    "A papaya has many seeds, but a mango has only one. Why?",
			Options: []string{"Papaya flowers do not need to be pollinated.", "The mango seed was made without fertilisation.", "The ovary of a papaya flower has many ovules.", "Mango flowers do not have an ovary."},
			answer:  "C",
			why:     "Each fertilised ovule becomes a seed. A papaya flower has many ovules, so its fruit can have many seeds.",
		},
		{
			Text:    "A brown dog and a white dog have puppies. Some of the puppies have both brown and white fur. Why?",
			Options: []string{"The puppies got features from the father only.", "The puppies' fur was coloured by the Sun.", "The puppies copied the colour of other dogs.", "The puppies got features from both parents."},
			answer:  "D",
			why:     "Young receive characteristics from both their father and their mother.",
		},
		{
			Text:    "A farmer grows plants in a closed greenhouse with no insects. He uses a small brush to touch one flower and then another. Why?",
			Options: []string{"To give the flowers water", "To scatter the seeds", "To move pollen from flower to flower", "To remove the petals"},
			answer:  "C",
			why:     "The brush does the job of insects by carrying pollen to the stigmas.",
		},
		{
			Text:    "Ali drops winged fruits from the same height on a windy day. Fruits with 2 cm wings land 1 m away, those with 4 cm wings land 3 m away and those with 6 cm wings land 5 m away. What do the results show?",
			Options: []string{"Fruits with shorter wings travelled further.", "The length of the wing made no difference.", "Fruits with wings cannot be carried by wind.", "Fruits with longer wings travelled further."},
			answer:  "D",
			why:     "The distance rose from 1 m to 5 m as the wings got longer.",
		},
		{
			Text:    "Which part of a flower makes pollen?",
			Options: []string{"Stigma", "Ovary", "Petal", "Anther"},
			answer:  "D",
			why:     "Pollen is made in the anthers, which are part of the male parts of the flower.",
		},
		{
			Text:    "Which of these plants reproduces from seeds?",
			Options: []string{"Moss", "Mango tree", "Bird's nest fern", "Staghorn fern"},
			answer:  "B",
			why:     "The mango tree has flowers and fruits with seeds. Mosses and ferns reproduce from spores.",
		},
	}},
	{Name: "Water", Questions: []Question{
		{
			Text:    "What is the white mist just above the spout of a boiling kettle made of?",
			Options: []string{"Tiny droplets of water", "Smoke", "Water vapour only", "Tiny pieces of ice"},
			answer:  "A",
			why:     "Steam cannot be seen. It cools in the air and condenses into tiny droplets, which we see as mist.",
		},
		{
			Text:    "Four identical cloths each held 100 g of water. After an hour in different places, the water left was 70 g in P, 40 g in Q, 85 g in R and 55 g in S. In which cloth did water evaporate the fastest?",
			Options: []string{"P", "Q", "R", "S"},
			answer:  "B",
			why:     "Q lost 60 g of water, which is more than P (30 g), R (15 g) and S (45 g).",
		},
		{
			Text:    "Which is the correct order of events in the water cycle?",
			Options: []string{"Water evaporates, vapour condenses into clouds, rain falls", "Vapour condenses into clouds, rain falls upwards, water melts", "Rain falls, clouds evaporate into rivers, water freezes in the Sun", "Water condenses in the sea, clouds melt, vapour falls as ice"},
			answer:  "A",
			why:     "The Sun heats water, the vapour rises and cools to form clouds, and the water returns as rain.",
		},
		{
			Text:    "Which is an example of reusing water?",
			Options: []string{"Washing a car with a running hose", "Watering plants with water used to wash vegetables", "Taking a longer shower", "Filling a bath to the top"},
			answer:  "B",
			why:     "The same water is used a second time, so less fresh water is needed.",
		},
		{
			Text:    "Why is water important for moving substances in our body?",
			Options: []string{"Water makes blood solid.", "Water pumps the heart.", "Blood is mostly water, so it can flow and carry substances.", "Water turns oxygen into food."},
			answer:  "C",
			why:     "Digested food and oxygen are carried around the body in the blood, which needs water to flow.",
		},
		{
			Text:    "Water at 25°C is put into a freezer at -18°C. How does its temperature change over a day?",
			Options: []string{"It falls to 0°C, stays there while the water freezes, then falls again.", "It falls to -18°C at once, then rises to 25°C.", "It stays at 25°C until the water becomes ice.", "It rises to 100°C, then falls to 0°C."},
			answer:  "A",
			why:     "While water freezes, its temperature stays at 0°C. After it has all become ice, the ice gets colder.",
		},
	}},
	{Name: "Plant transport", Questions: []Question{
		{
			Text:    "Humans have a heart that pumps blood to carry substances. Which statement about plants is true?",
			Options: []string{"They have a heart in the stem.", "They have blood in the roots.", "They do not carry any substances.", "They carry substances in tubes but have no heart."},
			answer:  "D",
			why:     "Food and water move through a plant in tubes. Plants do not have a heart or blood.",
		},
		{
			Text:    "All the water-carrying tubes to one leaf of a plant are cut. The other leaves are not harmed. The stem then stands in blue water. What will most likely be seen?",
			Options: []string{"Only the leaf with the cut tubes turns blue.", "Only the leaf with the cut tubes does not turn blue.", "All the leaves turn blue.", "None of the leaves turn blue."},
			answer:  "B",
			why:     "The blue water travels in the water-carrying tubes, so it cannot reach the leaf with the cut tubes.",
		},
		{
			Text:    "Potatoes grow underground and do not make food, but they contain a lot of food. How did the food get there?",
			Options: []string{"It was taken in from the soil.", "It was made by the roots.", "It was carried down from the leaves.", "It was carried up from stones in the ground."},
			answer:  "C",
			why:     "The leaves make food. The food-carrying tubes take it to the underground potatoes, where it is stored.",
		},
	}},
	{Name: "Human respiratory and circulatory systems", Questions: []Question{
		{
			Text:    "After a race, Sam's heart beats 150 times a minute. It beats 120 times a minute after 1 minute of rest, 95 after 2 minutes and 80 after 3 minutes. Why does it slow down?",
			Options: []string{"His muscles need more oxygen when he rests.", "His heart has run out of blood.", "His muscles need less oxygen when he rests.", "His lungs have stopped working."},
			answer:  "C",
			why:     "Resting muscles use less energy, so blood does not have to bring oxygen so quickly.",
		},
		{
			Text:    "Why should we wear a suitable mask outdoors when there is thick haze?",
			Options: []string{"It adds oxygen to the air.", "It makes our heart stop beating fast.", "It helps us to breathe in more smoke.", "It keeps many tiny particles out of our lungs."},
			answer:  "D",
			why:     "The tiny particles in haze can harm our lungs. A suitable mask filters many of them out.",
		},
		{
			Text:    "Why is it dangerous to lose a lot of blood?",
			Options: []string{"The stomach cannot receive any food.", "Less oxygen and digested food can reach the body.", "The bones become softer at once.", "Too much oxygen enters the brain."},
			answer:  "B",
			why:     "Blood carries oxygen and digested food. With too little blood, the organs cannot work well.",
		},
		{
			Text:    "A small toy gets stuck in a child's windpipe. Why is this an emergency?",
			Options: []string{"Food may not be able to reach the stomach.", "Air may not be able to reach the lungs.", "Blood may not be able to leave the heart.", "Water may not be able to leave the body."},
			answer:  "B",
			why:     "The windpipe carries air to the lungs. If it is blocked, the body cannot get oxygen.",
		},
		{
			Text:    "A fish keeps opening and closing its mouth under water. How does this help it to breathe?",
			Options: []string{"It fills its lungs with air.", "It pushes blood out of its mouth.", "It makes new water for the gills.", "It makes water flow over the gills."},
			answer:  "D",
			why:     "Water enters the mouth and flows over the gills, where oxygen in the water passes into the blood.",
		},
	}},
	{Name: "Electrical system", Questions: []Question{
		{
			Text:    "The thin wire inside a bulb is broken. Why does the bulb not light up?",
			Options: []string{"The battery has too much energy.", "The glass conducts the current.", "There is a gap in the circuit.", "The current flows faster."},
			answer:  "C",
			why:     "The broken wire makes a gap, so current cannot flow through the bulb.",
		},
		{
			Text:    "Mia wants to find out how the number of batteries affects the brightness of a bulb. What should she keep the same?",
			Options: []string{"The type of bulb", "The number of batteries", "The brightness of the bulb", "The result of each test"},
			answer:  "A",
			why:     "She changes only the number of batteries and observes the brightness. Everything else stays the same.",
		},
		{
			Text:    "One bulb is connected to a battery. A second identical bulb is then added in parallel. What happens to the first bulb?",
			Options: []string{"It stays about as bright as before.", "It becomes much dimmer.", "It goes out.", "It becomes twice as bright."},
			answer:  "A",
			why:     "Each bulb in parallel is connected to the battery by its own path, so adding one hardly affects the other.",
		},
		{
			Text:    "Why is a steel paper clip suitable for making a simple switch?",
			Options: []string{"It is an insulator and keeps the circuit open.", "It stores electricity like a battery.", "It conducts electricity and can be moved to close or open a gap.", "It gives out light when it is touched."},
			answer:  "C",
			why:     "When the clip touches both ends of the gap, current can flow through it.",
		},
		{
			Text:    "The plastic cover of a wire is torn and the metal inside can be seen. Why is it dangerous to touch?",
			Options: []string{"Current may flow through our body.", "The wire may freeze our hand.", "The plastic may become a magnet.", "The metal may stop conducting."},
			answer:  "A",
			why:     "The metal is a conductor. Without the plastic, we could get an electric shock.",
		},
	}},
}
