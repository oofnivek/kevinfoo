package science

// p4Paper8 is P4 Science Paper 8. Options are A to D in order.
var p4Paper8 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "Part X of a plant is green, thin and flat. Part Y grows underground and takes in water. Part Z joins X to Y. What are X, Y and Z?",
			Options: []string{"X is a root, Y is a leaf and Z is a stem.", "X is a stem, Y is a root and Z is a leaf.", "X is a leaf, Y is a root and Z is a stem.", "X is a leaf, Y is a stem and Z is a root."},
			answer:  "C",
			why:     "Most leaves are thin and flat, roots take in water from the soil and the stem joins the two.",
		},
		{
			Text:    "To find out if roots take in water, Ali puts a plant with roots in a bright, warm room and a plant without roots in a dark, cold room. Why is his test not fair?",
			Options: []string{"He changed more than one thing.", "He used two plants.", "He used a plant with roots.", "He should have used no water at all."},
			answer:  "A",
			why:     "The plants differ in their roots, and also in light and temperature. Only the roots should be different.",
		},
		{
			Text:    "Zara wants to find out if coloured water rises faster in a thick stem or in a thin stem. What should she measure?",
			Options: []string{"How many flowers each plant has", "How heavy the jar of water is", "How deep the roots grow in a week", "How high the colour rises in each stem in the same time"},
			answer:  "D",
			why:     "Comparing the heights after the same time shows in which stem the water rises faster.",
		},
		{
			Text:    "A rabbit ate all the leaves of a carrot plant, but the root was left in the soil. Soon the plant grew new leaves. Where did the food to grow the new leaves come from?",
			Options: []string{"Food stored in the root", "Light stored in the soil", "Food made by the soil", "Food brought by the rain"},
			answer:  "A",
			why:     "The carrot plant had stored food in its root. It used this food until the new leaves could make more.",
		},
		{
			Text:    "A farmer ties tall bean plants with thin stems to sticks. Which job of the stem do the sticks help with?",
			Options: []string{"Holding the plant upright", "Taking in water", "Making seeds", "Storing food"},
			answer:  "A",
			why:     "The thin stem cannot support the plant well, so the stick helps to hold it up.",
		},
	}},
	{Name: "Human body systems", Questions: []Question{
		{
			Text:    "Which body system is not matched correctly with its job?",
			Options: []string{"Respiratory system: takes in oxygen", "Circulatory system: carries blood", "Skeletal system: supports the body", "Muscular system: digests food"},
			answer:  "D",
			why:     "The muscular system helps the body to move. The digestive system digests food.",
		},
		{
			Text:    "Which three parts of the body all add digestive juices or saliva to food?",
			Options: []string{"Mouth, gullet, large intestine", "Mouth, stomach, small intestine", "Gullet, stomach, large intestine", "Mouth, lungs, small intestine"},
			answer:  "B",
			why:     "Saliva is added in the mouth. Digestive juices are added in the stomach and the small intestine.",
		},
		{
			Text:    "These events happen after we eat. P: water is absorbed from undigested food. Q: food is chewed. R: most digested food passes into the blood. S: food is mixed with stomach juices. What is the correct order?",
			Options: []string{"Q, R, S, P", "Q, S, R, P", "S, Q, P, R", "Q, S, P, R"},
			answer:  "B",
			why:     "Food is chewed in the mouth, then mixed with juices in the stomach. Digested food is absorbed in the small intestine, and water is absorbed in the large intestine.",
		},
		{
			Text:    "Some solid food is kept in digestive juice. The mass of solid food left is 10 g at the start, 8 g after 1 hour, 6 g after 2 hours and 4 g after 3 hours. If this pattern goes on, how much will be left after 4 hours?",
			Options: []string{"2 g", "3 g", "5 g", "6 g"},
			answer:  "A",
			why:     "The mass drops by 2 g every hour as the food is broken down. 4 g - 2 g = 2 g.",
		},
		{
			Text:    "The walls of the stomach keep squeezing while food is inside. How does this help digestion?",
			Options: []string{"It sends the food back to the mouth.", "It mixes the food with digestive juices.", "It pushes air into the food.", "It makes the food cold."},
			answer:  "B",
			why:     "When the food is mixed well, the digestive juices can reach all parts of it.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "Honey flows very slowly. Why is it still a liquid and not a solid?",
			Options: []string{"It has mass.", "It takes up space.", "It takes the shape of its container.", "It can be seen."},
			answer:  "C",
			why:     "All matter has mass and takes up space. Honey is a liquid because it flows and has no fixed shape.",
		},
		{
			Text:    "A can is filled with water right up to its spout. A stone is lowered in until it is fully under water, and 30 ml of water flows out of the spout. What is the volume of the stone?",
			Options: []string{"15 ml", "30 ml", "45 ml", "60 ml"},
			answer:  "B",
			why:     "The stone takes the place of the water that flowed out, so its volume is also 30 ml.",
		},
		{
			Text:    "100 ml of water has a mass of 100 g. What is the mass of 300 ml of the same water?",
			Options: []string{"100 g", "200 g", "300 g", "400 g"},
			answer:  "C",
			why:     "There is 3 times as much water, so the mass is 3 × 100 g = 300 g.",
		},
		{
			Text:    "Gas from one small metal tank can fill many large balloons. How can so much gas fit in the small tank?",
			Options: []string{"The gas was compressed into the tank.", "The gas in the tank has no mass.", "The gas in the tank is a solid.", "The tank becomes bigger when it is filled."},
			answer:  "A",
			why:     "A gas has no fixed volume, so a lot of it can be squeezed into a small space.",
		},
		{
			Text:    "Raj sweeps an open plastic bag through the air and quickly ties it. The bag is puffed up and cannot be pressed flat. What does this show?",
			Options: []string{"Air has a fixed shape.", "Air takes up space.", "Air has no mass.", "The bag is empty."},
			answer:  "B",
			why:     "The bag is filled with air. The air takes up the space inside the bag, so it cannot be pressed flat.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "Wen looks through a small hole in a closed, dark box and cannot see the toy inside. When a flap on top is opened, the toy can be seen. Why?",
			Options: []string{"The toy starts to give out light.", "Her eyes send light into the box.", "The toy moves closer to the hole.", "Light enters the box and the toy reflects it."},
			answer:  "D",
			why:     "The toy is not a source of light. It can be seen only when light falls on it and is reflected into her eyes.",
		},
		{
			Text:    "Nora wants to find out which material makes the darkest shadow. She uses the same torch each time. What else should she keep the same?",
			Options: []string{"The material of the sheets", "How dark each shadow is", "How much light passes through each sheet", "The size of the sheets and where they are placed"},
			answer:  "D",
			why:     "Only the material should change. The darkness of the shadow is what she is finding out.",
		},
		{
			Text:    "A small ball is placed straight behind a much bigger box, and a torch shines at the box from the front. Both are in front of a wall. The ball is completely in the box's shadow. What shadow is on the wall?",
			Options: []string{"Only the shadow of the ball", "Two separate shadows", "Only the shadow of the box", "No shadow at all"},
			answer:  "C",
			why:     "The box blocks the light before it reaches the ball, so the ball does not make its own shadow on the wall.",
		},
		{
			Text:    "A lamp shines straight down on a round bottle standing on a table. Where is the shadow of the bottle?",
			Options: []string{"On the ceiling above the lamp", "On the side of the bottle facing the lamp", "On the wall far away from the bottle", "On the table, close around the bottle's base"},
			answer:  "D",
			why:     "The light comes from right above, so the shadow falls on the table directly below and around the bottle.",
		},
		{
			Text:    "When is an electric bulb a source of light?",
			Options: []string{"All the time, because it is made of glass", "Only when the Sun shines on it", "Only when it is switched on and glowing", "When it is switched off in a dark room"},
			answer:  "C",
			why:     "A source of light gives out its own light. A bulb that is off can only reflect light.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "Very hot water is poured into a thick, cold glass and the glass cracks. Why?",
			Options: []string{"The glass becomes too cold.", "The hot water makes the glass lose heat.", "The hot water makes the glass heavier.", "The inside of the glass expands before the outside does."},
			answer:  "D",
			why:     "Glass is a poor conductor of heat. The inside gains heat and expands first, and this can crack the glass.",
		},
		{
			Text:    "Water is heated steadily. It is at 20°C at the start, 35°C after 1 minute and 50°C after 2 minutes. If this pattern goes on, what will its temperature be after 3 minutes?",
			Options: []string{"50°C", "55°C", "65°C", "85°C"},
			answer:  "C",
			why:     "The temperature rises by 15°C every minute. 50°C + 15°C = 65°C.",
		},
		{
			Text:    "Which is most likely to be the body temperature of a healthy child?",
			Options: []string{"7°C", "17°C", "37°C", "77°C"},
			answer:  "C",
			why:     "A healthy person's body temperature is about 37°C.",
		},
		{
			Text:    "A metal bench and a wooden bench are both at 45°C after being in the sun. Why does the metal bench feel hotter?",
			Options: []string{"Metal conducts heat to our body faster.", "The metal bench has a higher temperature.", "Wood takes heat away from our body.", "Metal makes its own heat."},
			answer:  "A",
			why:     "The benches are at the same temperature, but metal is a better conductor of heat, so more heat reaches our skin quickly.",
		},
		{
			Text:    "A tiny spark from a sparkler is much hotter than the warm water in a bathtub. Why does the bathtub of water still have more heat?",
			Options: []string{"The water is at a higher temperature.", "There is much more water than there is spark.", "Sparks do not have any heat.", "Heat and temperature are the same thing."},
			answer:  "B",
			why:     "The amount of heat depends on how much matter there is, not only on temperature. The spark is very tiny.",
		},
	}},
}
