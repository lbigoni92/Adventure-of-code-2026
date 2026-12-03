# Advent of Code 2026

Raccolta personale dei testi e delle mie soluzioni per [Advent of Code 2026](https://adventofcode.com/2026).

Quest'anno l'evento dura **12 giorni** (1–12 dicembre). Ogni giorno escono due enigmi: il secondo si sblocca dopo aver risolto il primo, e ognuno vale una stella.

## Uso dell'intelligenza artificiale

Le soluzioni sono scritte interamente da me. L'IA mi ha aiutato solo in due cose:

- **tradurre in italiano** i testi degli enigmi (i file `testo.md`);
- **impostare la struttura** del progetto (cartelle, `go.mod`, questo README).

La logica e il codice delle soluzioni (`main.go`) non sono stati generati dall'IA.

## Struttura

```
Adventure of code 2026/
├── README.md        questo file
├── go.mod           modulo Go unico per tutti i giorni
├── Day1/
│   ├── testo.md     testo dell'enigma tradotto in italiano (Parte 1 e Parte 2)
│   ├── input.txt    il mio input personale (da scaricare dal sito)
│   ├── example.txt  input di esempio preso dal testo
│   └── main.go      la mia soluzione in Go
├── Day2/
└── ...
```

## Come lo uso, giorno per giorno

1. Creo la cartella `DayN/` del giorno.
2. Metto in `testo.md` il testo dell'enigma tradotto in italiano.
3. Scarico il mio input da `https://adventofcode.com/2026/day/N/input` e lo salvo come `input.txt`.
4. Scrivo la soluzione della Parte 1 nella cartella del giorno e segno la risposta in `testo.md`.
5. Quando si sblocca la Parte 2, aggiungo il testo e risolvo anche quella.

## Eseguire una soluzione

```
cd Day1
go run .               # usa input.txt
go run . example.txt   # usa l'esempio
```

