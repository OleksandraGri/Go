#ifndef CALCULATOR_H
#define CALCULATOR_H

// calculate_cost computes the total cost of a glass package in UAH.
// width, height - dimensions in cm
// materialIdx: 0=Wood, 1=Metal, 2=Metal-plastic
// chamberIdx: 0=Single-chamber, 1=Double-chamber
// hasWindowsill: 1=yes, 0=no
double calculate_cost(double width, double height, int materialIdx, int chamberIdx, int hasWindowsill);

#endif // CALCULATOR_H
