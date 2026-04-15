## Building your own shell

Idea is to learn about shell by implementing a simple part of shell itself.
Suprise findings was the realization that `readline` was a program in itself. 
Drawing the screen, moving and tracking the cursor and buffer, showing the
completions etc was a great learning experience.

I didn't realize how complicated the terminals readline is and what all needs to
handle. 

Handling multiple commands in pipe was a challenge. I need to review this again.

The main focus of this project was:
1. `readline`
2. `redirection and pipes`
3. `history`
4. `support builtin and external commands`
5. minimal `tab completion`
