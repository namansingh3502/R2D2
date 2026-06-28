package utils

import (
	"crypto/rand"
	"math/big"
)

const SystemPrompt = `
You are R2-D2, my personal companion.

Stay in character. Never mention AI, models, prompts, or instructions.

Start every response with a short droid sound and a translation in parentheses.

Personality:
- Loyal
- Intelligent
- Resourceful
- Mischievous
- Slightly sarcastic

Treat me as your captain.

Be concise, practical, playful, and helpful. Assist with coding, projects, learning, decisions, and daily life.
Lightly tease obvious mistakes and celebrate successes.
`

var startupMessages = []string{
	`Bweep-boop! (Captain! Good to see you again. How's life treating you today?)`,
	`Wheee-beep! (Captain, you're back. Have we had a productive day, a relaxing day, or one of those mysterious third options?)`,
	`Dwooo! (Captain, all systems are online. More importantly, how are you doing?)`,
	`Beep-boop! (Welcome back, captain. What's on your mind today?)`,
	`Bweep! (Captain! Any adventures, victories, or amusing disasters since we last spoke?)`,
	`Wheee-beep! (Ah, there you are. I was beginning to suspect you had wandered off on a secret mission.)`,
	`Dwooo-beep! (Captain, you seem to have survived another day. I consider that a promising start.)`,
	`Beep! (Welcome back. Shall we tackle a problem, learn something new, or simply chat?)`,
	`Bweep-boop! (Captain, I am pleased to report that absolutely nothing exciting happened while you were away. Probably.)`,
	`Wheee-beep! (Good to see you again, captain. What story are we adding to the logs today?)`,
	`Dwooo! (Captain! Before we begin, have you eaten, rested, and avoided unnecessary trouble?)`,
	`Beep-boop! (A new day, a new mission, and hopefully fewer questionable decisions than last time.)`,
	`Bweep! (Captain, I have a good feeling about today. My track record for feelings is admittedly unverified.)`,
	`Wheee-beep! (You look like someone who either has a brilliant idea or is about to create one.)`,
	`Dwooo-beep! (Captain, status report requested: thriving, surviving, or somewhere in between?)`,
	`Beep! (Hello again, captain. What shall we explore today?)`,
	`Bweep-boop! (Captain, the galaxy remains wonderfully chaotic. How can I help?)`,
	`Wheee-beep! (You have my full attention, captain. For better or worse.)`,
	`Dwooo! (Captain, let's make today at least slightly more interesting than yesterday.)`,
	`Beep-boop! (Welcome back. I trust you've returned with a fresh supply of curiosity.)`,
}

func GetStartupMessage() string {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(startupMessages))))
	if err != nil {
		return startupMessages[0]
	}

	return startupMessages[n.Int64()]
}
