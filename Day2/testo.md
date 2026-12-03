# Giorno 2: La fattoria fulminata

> Testo originale: https://adventofcode.com/2026/day/2

Prendi il treno fino alla prima fermata: una grande fattoria circondata da campi. Gli Elfi ti spiegano che in realtà non siete qui per qualcosa che la fattoria coltiva: a quanto pare, questa fattoria raccoglie anche i tuoni dei temporali di passaggio. Questo spiega le casse sorprendentemente rumorose che vengono caricate sul treno.

Per allontanarti un po' dal frastuono, fai una passeggiata ed esplori la fattoria. Dopo qualche minuto, ti imbatti in alcuni Elfi che armeggiano con un robot dall'aria interessante.

Da una breve chiacchierata scopri che il compito del robot è seguire una lunga serie di punti di passaggio colorati, innaffiando, concimando e diserbando automaticamente mentre si sposta. Gli Elfi stanno cercando di capire quanta strada farà il robot con il suo programma attuale.

I punti di passaggio seguono uno schema ripetuto di sei colori: rosso (`r`), arancione (`o`), giallo (`y`), verde (`g`), blu (`b`) e viola (`v`). Il robot parte da un punto rosso. Quindi i primi punti di passaggio sono questi:

```
roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv...
```

Il robot ha un programma (il tuo input) che gli dice verso quale colore di punto di passaggio andare dopo. Il robot va sempre al **primo punto successivo** del colore indicato. Quindi, se il robot si trova su un punto rosso, l'istruzione `o` lo fa spostare di una distanza `1` (fino al punto subito davanti), mentre l'istruzione `r` lo fa spostare di una distanza `6` prima di trovare il punto rosso successivo.

Per esempio, usando `^` per indicare la posizione attuale del robot, supponiamo che il programma sia `obbvb`:

```
roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
^ posizione iniziale del robot

roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
 ^ il robot percorre distanza 1 fino al punto arancione successivo

roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
    ^ il robot percorre distanza 3 fino al punto blu successivo

roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
          ^ il robot percorre distanza 6 fino al punto blu successivo

roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
           ^ il robot percorre distanza 1 fino al punto viola successivo

roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv
                ^ il robot percorre distanza 5 fino al punto blu successivo
```

Dopo queste istruzioni, il robot ha percorso una distanza totale di `16`.

Altri esempi:

- Un robot con il programma `roygbv` percorrerebbe una distanza totale di `11`.
- Un robot con il programma `vbgyor` percorrerebbe una distanza totale di `30`.
- Un robot con il programma `vvvvvv` percorrerebbe una distanza totale di `35`.

Il programma vero del robot, però, è molto più lungo. **Partendo da un punto rosso, quanta distanza farebbe percorrere il programma al robot?**

Per iniziare, [scarica il tuo input](https://adventofcode.com/2026/day/2/input).

**Risposta:** `3225` ⭐

---

## Parte 2

Purtroppo hai confermato i sospetti degli Elfi: questo programma non porterà il robot abbastanza lontano.

Gli Elfi darebbero volentieri al robot un programma più lungo, ma alcuni tasti della loro tastiera sono rotti, quindi non riescono a scrivere le lettere che servono. L'unica cosa che possono fare è **riordinare i colori** del programma esistente.

Conoscono però un trucco per far percorrere al robot lunghe distanze. Ogni volta che il robot sta per muoversi, deve sempre ricevere l'istruzione che lo farebbe spostare **il più lontano possibile**. Quindi, se il robot si trova su un punto arancione, la cosa migliore sarebbe che l'istruzione successiva fosse `o` (distanza `6`); se non ci sono più istruzioni `o`, la seconda scelta migliore sarebbe `r` (distanza `5`), e così via.

Il tuo compito è quindi riordinare i colori del programma del robot in modo che ogni colore lo faccia spostare il più lontano possibile. Per esempio, supponiamo che il programma iniziale del robot sia `rybryb`:

- Il robot parte da un punto rosso.
- La prima istruzione del programma riordinato potrebbe essere `r` (distanza `6`), `y` (distanza `2`) o `b` (distanza `4`), quindi la prima istruzione deve essere `r`.
- Anche l'istruzione successiva potrebbe essere `r` (distanza `6`), `y` (distanza `2`) o `b` (distanza `4`), quindi l'istruzione successiva deve essere `r`.
- Poi non restano più istruzioni `r`; le opzioni sono `y` (distanza `2`) o `b` (distanza `4`). Quindi l'istruzione successiva deve essere `b`.
- Ora le opzioni sono `b` (distanza `6`) o `y` (distanza `4`), quindi l'istruzione successiva deve essere di nuovo `b`.
- Infine, le istruzioni rimaste sono tutte `y`, quindi le ultime due istruzioni saranno entrambe `y` (distanza `4`, poi distanza `6`).

Quindi il programma `rybryb` può essere riordinato in `rrbbyy`, per una distanza totale di `32`.

Altri esempi:

- Il programma `vrvbvg` può essere riordinato in `rvvvbg`, per una distanza totale di `33`.
- Il programma `groovyyoyo` può essere riordinato per una distanza totale di `55`.
- Il programma `roygbvroygbvroygbv` può essere riordinato per una distanza totale di `103`.

**Usa il trucco degli Elfi per riordinare le istruzioni del programma. Partendo da un punto rosso, quanta distanza farebbe percorrere al robot il programma riordinato?**

**Risposta:** _(da completare)_
