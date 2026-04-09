#include "calculator.h"

// Prices per 1 cm² in UAH: [materialIdx][chamberIdx]
// materialIdx: 0=Wood, 1=Metal, 2=Metal-plastic
// chamberIdx:  0=Single-chamber, 1=Double-chamber
static const double PRICES[3][2] = {
    {2.5, 3.0},  // Wood
    {0.5, 1.0},  // Metal
    {1.5, 2.0}   // Metal-plastic
};

static const double WINDOWSILL_PRICE = 350.0;

double calculate_cost(double width, double height, int materialIdx, int chamberIdx, int hasWindowsill) {
    double area = width * height;
    double pricePerCm2 = PRICES[materialIdx][chamberIdx];
    double total = area * pricePerCm2;
    if (hasWindowsill) {
        total += WINDOWSILL_PRICE;
    }
    return total;
}
