# Giorno 3: La foresta nebbiosa

> Testo originale: https://adventofcode.com/2026/day/3

Il treno si ferma in una grande foresta avvolta nella nebbia. Gli Elfi sono qui per il [petricore](https://it.wikipedia.org/wiki/Petricore), e hanno bisogno del petricore della migliore qualità possibile. Il petricore migliore proviene dalle foreste naturali, ma gli Elfi non riescono a ricordare se questa parte della foresta sia [naturale](https://en.wikipedia.org/wiki/Old-growth_forest) o [artificiale](https://en.wikipedia.org/wiki/Tree_plantation).

I protocolli locali di [imboschimento](https://en.wikipedia.org/wiki/Afforestation) prevedono che gli alberi delle foreste artificiali siano distanziati in modo abbastanza regolare, il che fa sì che a volte compaiano in disposizioni prevedibili. Anche se la foresta è stata lasciata incustodita per un po', queste disposizioni prevedibili a volte si riescono ancora a individuare.

Ed è qui che entri in gioco tu. Gli Elfi ti consegnano una mappa di tutti gli alberi della zona (il tuo input dell'enigma).

La mappa è una griglia in cui ogni posizione contiene un albero (`#`) oppure solo terreno (`.`). Il tuo compito è **contare quante volte quattro alberi si trovano esattamente ai quattro angoli di un [quadrato](https://it.wikipedia.org/wiki/Quadrato) allineato alla griglia**.

---

## Parte 1

Per esempio, ognuna di queste piccole mappe contiene **un** quadrato:

```
#...#
.....
.....
.....
#...#

```

```
.#..#
.....
.....
.#..#
.....

```

```
.....
.....
.##..
.##..
.....

```

```
#.###
.##.#
##.##
.#.#.
.##.#

```

Queste mappe contengono ciascuna **due** quadrati:

```
#..#
.##.
.##.
#..#

```

```
#...#
.....
..#.#
.....
#.#.#

```

```
#...#..
.......
..#...#
.......
#...#..
.......
..#...#

```

```
.##..
.##.#
.....
#.##.
..##.

```

Questa mappa contiene `5` quadrati (quattro piccoli e uno grande):

```
#.#.#
.....
#.#.#
.....
#.#.#

```

Questa mappa contiene `30` quadrati:

```
#####
#####
#####
#####
#####

```

**Analizza la mappa di tutti gli alberi della zona. Quanti quadrati contiene la mappa?**

Per iniziare, [scarica il tuo input](https://adventofcode.com/2026/day/3/input) e salvalo in `input.txt`.

**Risposta:** _(da completare)_

---

## Parte 2

Mentre stai finendo la tua analisi, uno degli Elfi fa notare che in realtà i protocolli locali di imboschimento non richiedono che gli alberi siano piantati allineati alla griglia. I quadrati che ne risultano potrebbero essere **ruotati**!

Il tuo compito è di nuovo contare i quadrati, ma ora dovrai includere **quadrati con qualsiasi rotazione**. Per esempio, ognuna di queste mappe contiene **un** quadrato:

```
#...#
.....
.....
.....
#...#

```

```
.#...
....#
.....
#....
...#.

```

```
..#..
.....
#...#
.....
..#..

```

```
....#..
.......
#......
.......
......#
.......
..#....

```

Queste mappe contengono ciascuna `6` quadrati (quattro quadrati piccoli, uno medio e uno grande):

```
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#

```

```
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..

```

Questa mappa contiene `5` quadrati:

```
#.###
.##.#
##.##
.#.#.
.##.#

```

Questa mappa contiene `196` quadrati:

```
#######
#######
#######
#######
#######
#######
#######

```

**Analizza di nuovo la tua mappa. Contando anche i quadrati ruotati, quanti quadrati contiene la mappa?**

**Risposta:** _(da completare)_
