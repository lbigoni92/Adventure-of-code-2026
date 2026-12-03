# Giorno 1: Il capanno polveroso

> Testo originale: https://adventofcode.com/2026/day/1

"Allora, hai presente il brutto tempo che abbiamo avuto ultimamente?" Il cappello dell'Elfa le vola quasi via dalla testa mentre ti guida verso la periferia del complesso del Polo Nord. "Gli aerei non riescono a volare da un po', il che significa che stiamo esaurendo le scorte. Se non riceviamo presto nuovi pezzi, non avremo il tempo di preparare tutti i regali per Natale!"

Ti guida dietro un angolo, verso un edificio in cui non sei mai entrato. "Certo, non abbiamo sempre usato gli aerei." Quasi inciampi su un lungo pezzo di metallo mentre lei spinge lentamente una porta arrugginita sul lato dell'edificio. Ai tuoi occhi servono alcuni istanti per abituarsi al buio; all'inizio riesci a distinguere solo polvere e ragnatele.

"Il che ci porta al nostro piano di riserva." Finalmente riesci a mettere a fuoco la grande macchina al centro della stanza: è un gigantesco treno di Natale! Gli Elfi stanno pulendo, organizzando, caricando e preparando in fretta il treno per una partenza immediata.

L'Elfa ti guida con attenzione attraverso il caos. "C'è una vecchia rete ferroviaria che raggiunge abbastanza strutture importanti qui intorno da procurarci ciò che ci serve, se fai in fretta." È evidente che gli Elfi hanno già deciso che sarai tu ad andare in questa missione.

Per salvare il Natale, gli Elfi hanno bisogno che tu torni con le scorte necessarie entro il **12 dicembre**.

Raccogli stelle risolvendo enigmi. Ogni giorno vengono resi disponibili due enigmi; il secondo si sblocca quando completi il primo. Ogni enigma assegna una stella. Buona fortuna!

---

## Parte 1

Mancano solo altri sei tipi di oggetti che gli Elfi devono trovare e caricare sul treno prima che possa partire. Tutte le casse, le cisterne, le scatole e i contenitori sono etichettati con il numero ID del tipo di oggetto che contengono; gli Elfi hanno persino trovato un elenco con il numero ID di ogni contenitore (il tuo input dell'enigma) da consultare.

Purtroppo, anche se un tempo qui c'era chiaramente un accurato sistema di gestione dell'inventario, quei registri sembrano essere andati perduti, e quindi nessuno ricorda cosa significhi davvero ciascun ID.

Ti avvicini a un gruppo di Elfi che sta cercando gli **aggeggi**, i **marchingegni** e gli **apparati**. Non hanno avuto fortuna frugando tra centinaia di casse, ma uno degli Elfi sembra ricordare che un tempo avevano moltissimi apparati, marchingegni e aggeggi.

Forse c'è un modo più rapido per trovare ciò che cercano: **individua i tre ID più frequenti nell'elenco**. Per esempio:

```
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76

```

In questo elenco, i tre ID più frequenti sono `76`, `57` e `43`. Di sicuro sono gli ID degli aggeggi, dei marchingegni e degli apparati! (Moltiplicando tra loro questi ID si ottiene `186276`.)

**Analizza il tuo elenco di ID. Cosa ottieni moltiplicando tra loro i tre ID che compaiono più spesso?**

Per iniziare, [scarica il tuo input](https://adventofcode.com/2026/day/1/input).

**Risposta:** `30132480` ⭐

---

## Parte 2

Ha funzionato alla perfezione! Gli Elfi trovano in fretta tutti i marchingegni, gli apparati e gli aggeggi di cui hanno bisogno.

Mentre vengono caricati sul treno, vai ad aiutare gli Elfi che cercano gli ultimi tre tipi di oggetti che servono: **cosi**, **cosetti** e **viti**. Una delle Elfe ricorda vagamente che suo nonno si lamentava di dover attraversare tutto il capanno ogni volta che gli serviva un cosetto, un coso o una vite, perché di ognuno c'erano sempre pochissimi contenitori.

Questa volta dovrai **individuare i tre ID meno frequenti nell'elenco**. Nell'elenco di esempio della Parte 1, i tre ID meno frequenti sono `45`, `78` e `55`; moltiplicati tra loro danno `193050`.

Esempio (lo stesso della Parte 1):

```
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76

```

**Analizza di nuovo il tuo elenco di ID. Cosa ottieni moltiplicando tra loro i tre ID che compaiono meno spesso?**

**Risposta:** `13971330`
