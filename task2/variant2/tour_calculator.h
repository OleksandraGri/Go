#ifndef TOUR_CALCULATOR_H
#define TOUR_CALCULATOR_H

// calculate_tour_cost computes the total tour cost in USD.
// days - number of travel days
// tickets - number of tickets
// countryIdx: 0=Bulgaria, 1=Germany, 2=Poland
// seasonIdx: 0=Summer, 1=Winter
// hasGuide: 1=yes, 0=no
// isLux: 1=luxury room (+20%), 0=standard
double calculate_tour_cost(int days, int tickets, int countryIdx, int seasonIdx, int hasGuide, int isLux);

#endif // TOUR_CALCULATOR_H
