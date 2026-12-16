package science

// p4Paper4 is P4 Science Paper 4. Options are A to D in order.
var p4Paper4 = []Topic{
	{Name: "Plant parts", Questions: []Question{
		{
			Text:    "Sugar is taken from the thick stems of sugar cane plants. What does this show about some stems?",
			Options: []string{"They can take in light from the soil.", "They can grow without water.", "They can turn into roots.", "They can store food."},
			answer:  "D",
			why:     "Sugar is food made by the plant. The sugar cane stores it in its stem.",
		},
		{
			Text:    "Nina put a white flower in red water and a similar white flower in plain water. Only the first flower got red streaks. Why did she use the plain water?",
			Options: []string{"To show that the red colour came from the red water", "To make the first flower redder", "To make both flowers grow roots", "To keep the first flower warm"},
			answer:  "A",
			why:     "The two set-ups differ only in the colour of the water, so she can be sure the red water made the difference.",
		},
		{
			Text:    "Which observation shows that the stem of a plant supports it?",
			Options: []string{"The roots grow down into the soil.", "The leaves are green.", "The leaves and flowers are held up above the ground.", "The soil becomes dry after a few days."},
			answer:  "C",
			why:     "The stem keeps the plant upright and holds up its leaves and flowers.",
		},
		{
			Text:    "Rain washes away less soil from a slope covered with plants than from a bare slope. Which plant parts hold the soil together?",
			Options: []string{"Flowers", "Roots", "Fruits", "Seeds"},
			answer:  "B",
			why:     "Roots spread out through the soil and help to hold it in place.",
		},
		{
			Text:    "Three similar plants were given the same light and water. The plant with 12 leaves grew 6 cm, the one with 8 leaves grew 4 cm and the one with 4 leaves grew 2 cm. What does this test show?",
			Options: []string{"The plants with more leaves grew more.", "The plants with fewer leaves grew more.", "All the plants grew by the same height.", "The number of leaves made no difference."},
			answer:  "A",
			why:     "Leaves make food for the plant. In this test, the plants with more leaves grew more.",
		},
	}},
	{Name: "Human body systems", Questions: []Question{
		{
			Text:    "Which system works with the bones to move the body?",
			Options: []string{"Digestive system", "Respiratory system", "Circulatory system", "Muscular system"},
			answer:  "D",
			why:     "Muscles pull on bones to move parts of the body.",
		},
		{
			Text:    "How are the mouth and the stomach alike?",
			Options: []string{"Both of them have teeth.", "Most digested food passes into the blood in both of them.", "Food is broken down in both of them.", "Both of them remove water from waste."},
			answer:  "C",
			why:     "Teeth and saliva break food down in the mouth. Digestive juices break it down further in the stomach.",
		},
		{
			Text:    "The small intestine is very long, and its inner wall has many folds. How does this help the body?",
			Options: []string{"Food can skip the stomach.", "There is more surface to absorb digested food.", "Food can be chewed again.", "Waste can be stored for many years."},
			answer:  "B",
			why:     "More surface means that digested food can pass into the blood faster.",
		},
		{
			Text:    "Which organ is correctly matched with its system?",
			Options: []string{"Lungs: respiratory system", "Heart: digestive system", "Stomach: skeletal system", "Small intestine: circulatory system"},
			answer:  "A",
			why:     "We breathe with our lungs. The heart is in the circulatory system, and the stomach and small intestine are in the digestive system.",
		},
		{
			Text:    "Ken crushes one sugar cube and leaves another whole. He stirs each one into the same amount of water, and the crushed one dissolves faster. Which part of digestion is most like the crushing?",
			Options: []string{"Food moving down the gullet", "Water being absorbed in the large intestine", "Teeth chewing food", "Waste leaving the body"},
			answer:  "C",
			why:     "Chewing also breaks something large into small pieces, which have more surface in contact with the liquid around them.",
		},
	}},
	{Name: "Matter", Questions: []Question{
		{
			Text:    "A toy is on one side of a beam balance. It balances with three 20 g masses and one 5 g mass on the other side. What is the mass of the toy?",
			Options: []string{"25 g", "65 g", "80 g", "100 g"},
			answer:  "B",
			why:     "3 × 20 g = 60 g, and 60 g + 5 g = 65 g.",
		},
		{
			Text:    "X has a fixed volume but no fixed shape. Y has a fixed shape. Z can be compressed easily. What are X, Y and Z?",
			Options: []string{"X is a solid, Y is a liquid and Z is a gas.", "X is a gas, Y is a solid and Z is a liquid.", "X is a liquid, Y is a gas and Z is a solid.", "X is a liquid, Y is a solid and Z is a gas."},
			answer:  "D",
			why:     "A liquid takes the shape of its container but keeps its volume. A solid keeps its shape. A gas can be squeezed into a smaller space.",
		},
		{
			Text:    "A pail is filled to the top with water. When a brick is lowered into it, some water spills out. Why?",
			Options: []string{"The brick takes up space and pushes some water out.", "The brick absorbs all the water.", "The brick makes the water lose its mass.", "The brick makes the pail smaller."},
			answer:  "A",
			why:     "Two things cannot be in the same space at the same time, so the brick pushes away some of the water.",
		},
		{
			Text:    "A jug holds 500 ml of juice. Two cups are filled from it with 150 ml of juice each. How much juice is left in the jug?",
			Options: []string{"100 ml", "150 ml", "200 ml", "350 ml"},
			answer:  "C",
			why:     "2 × 150 ml = 300 ml, and 500 ml - 300 ml = 200 ml. The total volume of the juice does not change.",
		},
		{
			Text:    "Perfume is sprayed in one corner of a closed room. Soon it can be smelled all over the room. What does this show about a gas?",
			Options: []string{"It has a fixed shape.", "It spreads out to fill the space it is in.", "It stays where it is released.", "It does not have mass."},
			answer:  "B",
			why:     "A gas has no fixed shape or volume, so the perfume gas spreads through the whole room.",
		},
	}},
	{Name: "Light", Questions: []Question{
		{
			Text:    "Some cyclists wear shiny strips on their clothes at night. How do the strips help drivers to see them?",
			Options: []string{"The strips give out their own light.", "The strips absorb all the light from the car.", "The strips reflect light from the car into the driver's eyes.", "The strips make a dark shadow on the car."},
			answer:  "C",
			why:     "The strips are not a source of light. They reflect the light from the car's headlights very well.",
		},
		{
			Text:    "The Moon is not a source of light. Why can we see it at night?",
			Options: []string{"It reflects light from the Sun.", "It reflects light from our eyes.", "It burns like a candle.", "It stores light in the day and gives it out at night."},
			answer:  "A",
			why:     "Light from the Sun falls on the Moon. The Moon reflects some of it into our eyes.",
		},
		{
			Text:    "A toy is placed between a torch and a screen. The torch and screen do not move. When the toy is 10 cm from the torch, its shadow is 24 cm tall. At 20 cm the shadow is 12 cm tall, and at 30 cm it is 8 cm tall. How tall could the shadow be at 40 cm?",
			Options: []string{"24 cm", "12 cm", "8 cm", "6 cm"},
			answer:  "D",
			why:     "The shadow gets shorter as the toy moves away from the torch, so it must be shorter than 8 cm.",
		},
		{
			Text:    "Lina wants to find out how the distance between a toy and a torch affects the size of the toy's shadow. What should she change?",
			Options: []string{"The size of the toy", "The distance between the toy and the torch", "The shape of the toy", "The distance between the torch and the screen"},
			answer:  "B",
			why:     "In a fair test, she changes only the thing she is testing and keeps everything else the same.",
		},
		{
			Text:    "A wooden doll is painted red, yellow and blue. A white torch shines on it and its shadow falls on a white wall. What does the shadow look like?",
			Options: []string{"Red, yellow and blue, like the doll", "White, with the doll's face showing", "Bright, like the light from the torch", "Dark, with only the outline of the doll"},
			answer:  "D",
			why:     "The wood blocks the light. The shadow is the place the light does not reach, so it is dark and has no details.",
		},
	}},
	{Name: "Heat", Questions: []Question{
		{
			Text:    "A foam box has many tiny pockets of air. How does it help to keep ice cream frozen?",
			Options: []string{"It slows down heat moving in from outside.", "It gives out cold to the ice cream.", "It conducts heat to the ice cream quickly.", "It makes the outside air colder."},
			answer:  "A",
			why:     "Trapped air is a poor conductor of heat, so the ice cream gains heat slowly. Cold is not something that moves.",
		},
		{
			Text:    "Ali puts one hand in hot water and the other in icy water. Then he puts both hands in the same bowl of tap water. The tap water feels cool to one hand and warm to the other. What does this show?",
			Options: []string{"The bowl has two different temperatures.", "Tap water does not have a temperature.", "Our hands cannot measure temperature accurately.", "Icy water is hotter than tap water."},
			answer:  "C",
			why:     "The same water felt different to each hand. We need a thermometer to measure temperature accurately.",
		},
		{
			Text:    "Workers hang electric cables loosely between poles on a hot day. Why do they not pull the cables tight?",
			Options: []string{"The cables become heavier when it is cooler.", "The cables need room to contract when it is cooler.", "The cables expand when they lose heat.", "The cables conduct heat only when they are loose."},
			answer:  "B",
			why:     "Metal contracts when it loses heat. A tight cable could snap when the weather gets cooler.",
		},
		{
			Text:    "A tied balloon full of air is moved from a warm room into a refrigerator. After some time it is smaller, although no air has leaked out. Why?",
			Options: []string{"The air inside gained heat and expanded.", "The air inside gained cold and expanded.", "The air inside lost all its mass.", "The air inside lost heat and contracted."},
			answer:  "D",
			why:     "Gases contract when they lose heat. The balloon still has the same air, but the air takes up less space.",
		},
		{
			Text:    "Pot P has 200 ml of water and pot Q has 800 ml. The pots are the same, and the water in both starts at 25°C. They are heated in the same way for one minute, and neither boils. Which water is hotter now?",
			Options: []string{"Q, because it has more water to heat", "Both are equally hot, because they were heated for the same time", "P, because it has less water to heat", "Neither, because both are still at 25°C"},
			answer:  "C",
			why:     "Both gain about the same amount of heat. With less water, the temperature of P rises more.",
		},
	}},
}
