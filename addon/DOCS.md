# BombeCam

BombeCam mette in locale le telecamere Osaio/Anticore: streaming RTSP, HLS e WebRTC
sul tuo Home Assistant, senza passare dal cloud del produttore, con registrazione
sul disco, con l'integrazione Home Assistant inclusa.

## Cosa include

- **Gateway BombeCam** (il servizio che gestisce le telecamere)
- **MediaMTX** (server streaming locale)
- **Registrazione automatica** di ogni stream in MP4 frammentato
- **Integrazione Home Assistant inclusa nell'add-on** e copiata in automatico
  in `custom_components` a ogni avvio, senza comandi da terminale

## Prima di iniziare

1. Disattiva un'eventuale installazione manuale di BombeCam già in esecuzione
   (`docker compose -p bombecam down`): le porte `8654`, `8554`, `8888` e `8889`
   non possono essere condivise.
2. Prendi nota delle credenziali del tuo account **Osaio** (email e password).
3. L'add-on usa la porta 8654 in chiaro sulla rete locale. Non esporla a
   internet.

## Installazione

1. **Impostazioni → Add-on → Add-on store → ⋮ → Repositories**
2. Aggiungi `https://github.com/oxi-git/BombeCam`
3. Installa **BombeCam** e configuralo
4. Avvia l'add-on
5. Lancia il discovery di Home Assistant: **Impostazioni → Dispositivi e
   servizi → Aggiungi integrazione → BombeCam**

## Configurazione

Opzioni principali, tutte nuovamente modificabili dopo l'installazione:

| Opzione | Descrizione |
|---|---|
| Nome / password amministratore | Crea l'account amministratore di BombeCam. Serve per l'integrazione Home Assistant. |
| Email / password Osaio | Credenziali usate da BombeCam per scoprire e configurare le telecamere. |
| Prefisso del paese dell'account | Il prefisso telefonico del paese dove è registrato l'account Osaio, per esempio `39` o `44`. **Non è la regione**: con `eu` il login viene rifiutato. Lascia vuoto se non sei sicuro e il gateway lo ricava dal fuso orario. |
| Telecamere da streammare | ID separati da virgola, presi dal discovery autenticato. Lascia vuoto per non avviare alcuno stream. |
| Indirizzo e porta pagina/API | Lascia `0.0.0.0:8654` per permettere all'integrazione Home Assistant di raggiungere il gateway. |
| Trasporto controlli (`cloud` / `mqtt`) | `cloud` è quello stabile. `mqtt` è sperimentale e richiede un broker Mosquitto locale. |
| Registra stream in locale | Attiva per conservare ogni stream come frammenti MP4 nell'archivio `recordings`. |
| Giorni di conservazione | Scaduto il numero di giorni, le registrazioni vengono cancellate. `0` le conserva per sempre. |
| Blocca il video nel cloud qui | Avvia il firewall delle telecamere dentro l'add-on. Vedi [Blocco del video nel cloud](#blocco-del-video-nel-cloud). |
| MAC delle telecamere | `NOME=MAC` separati da virgola. Serve solo al firewall qui sopra. |
| Regione Osaio (firewall) | Quali server Osaio il firewall lascia raggiungere. Vuoto usa la regione predefinita. |
| Blocca anche l'avvio dello stream | Impedisce alla telecamera di raggiungere il server di stream-setup di Osaio. Quasi tutte poi non riescono ad avviare lo stream locale: lascialo spento. |
| Indirizzo per gli altri dispositivi | L'indirizzo LAN di questa macchina, per esempio `192.168.1.12`. I link agli stream dati a Home Assistant e agli NVR lo usano. Vuoto li lascia su `127.0.0.1`, raggiungibile solo da qui. |
| Nomi aggiuntivi | Nomi separati da virgola a cui il gateway risponde, per esempio `bombecam.home.arpa`. Vedi [Aprire la pagina con un nome](#aprire-la-pagina-con-un-nome). |
| Installa l'integrazione Home Assistant | Copia l'integrazione dentro `custom_components` a ogni avvio. Lasciala accesa salvo che tu la gestisca da HACS. |

## Blocco del video nel cloud

L'add-on può tenere le telecamere sulla rete locale impedendo loro di mandare
il video a Osaio, lasciando funzionare i comandi dell'app. Il firewall
(`bombecam-net`) gira dentro l'add-on, quindi non serve più installarlo sul
router né accedere alla macchina via SSH.

1. Attiva **Blocca il video nel cloud qui**.
2. In **MAC delle telecamere** scrivi `NOME=MAC`, per esempio
   `portoncino=AA:BB:CC:DD:EE:FF`. Il MAC è quello dell'interfaccia della
   telecamera sul tuo WiFi, non l'ID Osaio.
3. Salva. Nell'add-on compare `[addon] camera firewall starting for ...`.

Il firewall scrive regole `nftables` nello spazio di rete dell'host: è per
questo che l'add-on chiede le capability `NET_ADMIN` e `NET_RAW`. Le regole
restano nel kernel anche quando l'add-on si ferma, così un riavvio non
sblocca le telecamere nemmeno per un istante. Spegnendo l'opzione, o
disinstallando l'add-on, le regole vengono rimosse.

Se attivi l'opzione senza compilare i MAC, l'add-on scrive un avviso nel log e
parte lo stesso: il resto funziona, senza blocco.

La verifica del firewall è nella pagina **Firewall** del gateway, che dice se
le regole sono applicate e su quale backend.

## Aprire la pagina con un nome

Il gateway rifiuta le richieste il cui `Host` non riconosce, come difesa contro
il DNS rebinding. Di suo conosce solo `localhost`, `127.0.0.1` e i letterali IP:
se apri `http://bombecam.home.arpa/` senza dirglielo, la pagina risponde

```json
{"error":"forbidden_host","message":"Host header rejected by local security boundary"}
```

In **Nomi aggiuntivi** elenca i nomi che usi, separati da virgola:

```
bombecam.home.arpa
```

Il nome funziona sia con sia senza la porta. Gli indirizzi IP continuano a
funzionare senza essere elencati, e i nomi non elencati restano rifiutati:
l'opzione allarga la lista, non disattiva il controllo.

## Aggiornare senza SSH

Gli aggiornamenti arrivano dal Supervisor: **Impostazioni → Add-on → BombeCam →
Aggiorna**. Non serve più `docker compose pull` né una sessione SSH sulla
macchina.

Se sulla macchina gira ancora lo stack manuale (`bombecam-gateway`,
`bombecam-firewall`, `bombecam-mediamtx`), fermalo prima di avviare l'add-on:
entrambi usano le stesse porte (`8554`, `8888`, `8889`, `8654`) e con
`network_mode: host` il secondo non parte.

## Porte usate (network host)

| Porta | Servizio |
|---|---|
| 8654 | Pagina web e API di BombeCam |
| 8653 | API del firewall locale (solo loopback) |
| 8554 | RTSP |
| 8888 | HLS |
| 8889 | WebRTC (TCP) |
| 8189 | WebRTC (UDP) |
| 9997 | API MediaMTX (solo loopback) |

## Integrazione Home Assistant

L'add-on porta con sé l'integrazione `bombecam` e la copia in
`/config/custom_components/bombecam` all'avvio, quindi non serve installare
nulla a mano: avvia l'add-on, riavvia Home Assistant, poi vai in
**Impostazioni → Dispositivi e servizi → Aggiungi integrazione → BombeCam**.
Se nel log vedi `integration files missing from the image`, la build non
contiene le sorgenti dell'integrazione.

L'add-on non tocca una copia già presente che non ha installato lui (per
esempio una messa da HACS o a mano): in quel caso il log dice
`leaving it alone` e continua. Puoi disattivare del tutto la copia
automatica con l'opzione **Installa l'integrazione Home Assistant**.

Una volta trovata da Home Assistant, l'integrazione chiede solo l'indirizzo
del gateway e le credenziali amministratore: il token API viene generato in
automatico, senza `curl` e senza passare dalla riga di comando. Se aggiorni
l'add-on e l'integrazione cambia, il gateway installa la nuova copia al
prossimo avvio; serve un riavvio di Home Assistant per caricarla.

L'esposizione nel contesto Home Assistant comprende per ogni telecamera:

- entità `camera` con lo stream RTSP
- pulsanti PTZ (sinistra, destra, su, giù, stop)
- interruttori luce di stato, rilevamento movimento, rilevamento suono,
  faretto
- selettore visione notturna
- sensore stato stream
- sensore registrazioni disponibili

## Registrazione

Quando la registrazione è attiva, ogni stream viene salvato come MP4
frammentato sotto il percorso `recordings` dell'add-on. Le registrazioni più
vecchie del numero di giorni impostato vengono cancellate automaticamente.
Usa la cronologia dell'entità `sensor.*recordings` per navigare le registrazioni
da Home Assistant.

## Risoluzione problemi

| Problema | Cosa controllare |
|---|---|
| Add-on non parte | Log dell'add-on. Verifica che non ci sia già un BombeCam in esecuzione (porte occupate). |
| Nessuna telecamera trovata | Verifica email/password Osaio e ripeti il discovery autenticato dalla pagina del gateway. |
| `invalid_auth` dall'integrazione | Controlla nome e password amministratore. L'integrazione genera un nuovo token automaticamente tramite re-auth. |
| Stream assente ma telecamera raggiungibile | Avvia prima lo stream dalla pagina web di BombeCam, poi aggiorna lo stato nell'integrazione. |
| Registrazioni vuote | Verifica che `recording_enabled` sia attivo e che `recording_retention_days` non stia già cancellando troppo presto. |

## Disinstallazione

Dalla pagina dell'add-on, usa **Disinstalla**. Le registrazioni restano nel
volume `recordings` finché non cancelli l'add-on anche dal punto di vista dei dati.

## Link

- Sorgenti e segnalazioni: <https://github.com/oxi-git/BombeCam>
- L'integrazione Home Assistant vive nello stesso repository: <https://github.com/oxi-git/BombeCam/tree/main/custom_components/bombecam>
- Progetto originario: <https://github.com/Fever-r/BombeCam>