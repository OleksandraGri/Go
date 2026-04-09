#include "tour_calculator.h"

// Daily prices in USD: [countryIdx][seasonIdx]
// countryIdx: 0=Bulgaria, 1=Germany, 2=Poland
// seasonIdx:  0=Summer, 1=Winter
static const double DAILY_PRICES[3][2] = {
    {100.0, 150.0},  // Bulgaria
    {160.0, 200.0},  // Germany
    {120.0, 180.0}   // Poland
};

static const double GUIDE_PRICE_PER_DAY = 50.0;
static const double LUX_MARKUP = 0.20;

double calculate_tour_cost(int days, int tickets, int countryIdx, int seasonIdx, int hasGuide, int isLux) {
    double dailyPrice = DAILY_PRICES[countryIdx][seasonIdx];
    double total = dailyPrice * (double)days * (double)tickets;
    if (isLux) {
        total *= (1.0 + LUX_MARKUP);
    }
    if (hasGuide) {
        total += GUIDE_PRICE_PER_DAY * (double)days;
    }
    return total;
}
