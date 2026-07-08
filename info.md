check problem.png 
shit works but spams heals and returns. add delay or some shit im too tired for this shit rn
it did stop eventualy but it seems like the delay on heals is too long while delay on check is too short or somrhing liek that. no i think its just hte cancel part,.,, fuh
fixed
now starting item pickup
1, define item pickup window
2, define each tiem cell
3, get health checkpos for each cell
4, puh em in the old scripts

5, profit

pickup inv has not fixed scaling, cannot get pos from current known main ui pos.
solution for now: 
detect when the manu is open, scan aera offset from topleft ui corner. then screenshot and calc based on working up from ui top untill you hit the black border of hte pickup ui. set poses
then use corner posses to scan through for the individual cells. mark all positions in a nested array. from each get relative bottle top pos and feed those back into a modifyed ver of old checker. cant use fixed check itterations, must adapt it to take an array of hte saved posses instead, provided by the ui pos setter.