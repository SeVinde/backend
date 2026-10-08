package seed

import (
	"errors"

	"gorm.io/gorm"

	"sevinde/internal/models"
)

// pageSeeds are the default content pages (Markdown). Bodies are written for a
// Romanian classifieds platform; edit them from the admin (table "pages").
var pageSeeds = []models.Page{
	{Slug: "terms", Title: "Termeni și condiții", SortOrder: 1, Body: termsBody},
	{Slug: "privacy", Title: "Politica de confidențialitate", SortOrder: 2, Body: privacyBody},
	{Slug: "help", Title: "Ajutor", SortOrder: 3, Body: helpBody},
	{Slug: "about", Title: "Despre SeVinde", SortOrder: 4, Body: aboutBody},
}

// seedPages creates the default pages that do not exist yet (matched by
// slug). Existing pages are left untouched, so edits made from the admin
// survive re-running the seed.
func seedPages(gdb *gorm.DB) (int, error) {
	created := 0
	for _, p := range pageSeeds {
		var existing models.Page
		err := gdb.Where("slug = ?", p.Slug).First(&existing).Error
		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return created, err
		}
		page := p
		page.IsPublished = true
		if err := gdb.Create(&page).Error; err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}

const termsBody = `# Termeni și condiții

*Ultima actualizare: 1 octombrie 2026*

Bine ai venit pe **SeVinde**, platforma de anunțuri gratuite pentru cumpărarea și vânzarea de produse și servicii între persoane din România. Prin crearea unui cont sau prin folosirea aplicației și a site-ului SeVinde („Platforma”) accepți prezentele termeni și condiții. Dacă nu ești de acord cu ei, te rugăm să nu folosești Platforma.

## 1. Cine suntem

Platforma este operată de SeVinde („noi”). SeVinde pune la dispoziție doar spațiul în care utilizatorii publică anunțuri și comunică între ei. **Nu suntem parte la tranzacțiile dintre utilizatori**, nu deținem și nu verificăm fizic produsele, nu încasăm plăți și nu garantăm calitatea, siguranța sau legalitatea bunurilor oferite.

## 2. Contul de utilizator

- Pentru a publica anunțuri, a trimite mesaje sau oferte ai nevoie de un cont. Trebuie să ai cel puțin 18 ani sau acordul părinților ori al tutorelui legal.
- Datele furnizate la înregistrare (nume, adresă de email, telefon, localitate) trebuie să fie reale și actualizate.
- Ești responsabil pentru păstrarea confidențialității parolei și pentru toate acțiunile făcute din contul tău. Dacă bănuiești o utilizare neautorizată, schimbă parola și anunță-ne imediat.
- O persoană poate avea un singur cont activ. Conturile create automat (boți) sunt interzise.

## 3. Publicarea anunțurilor

- Publicarea anunțurilor este gratuită. Un anunț este activ **60 de zile** de la publicare, după care expiră și poate fi reactivat de autor.
- Fiecare anunț trebuie să descrie un singur produs sau serviciu real, aflat în posesia ta sau pe care îl poți presta, să fie încadrat în categoria potrivită și să aibă un preț corect.
- Poți adăuga până la **10 fotografii** (JPG, PNG sau WEBP, maximum 8 MB fiecare). Fotografiile trebuie să înfățișeze produsul real; nu folosi imagini preluate de pe alte site-uri fără drept.
- Titlul și descrierea trebuie să fie în limba română, fără date de contact în text, fără cuvinte-cheie înșelătoare și fără majuscule excesive.
- Anunțurile duplicate (același produs publicat de mai multe ori) vor fi șterse.
- Pentru a preveni abuzurile, publicarea și unele acțiuni sunt protejate prin verificare captcha și sunt limitate ca număr pe oră.

## 4. Produse și servicii interzise

Este interzisă publicarea de anunțuri pentru:

- arme, muniție, explozibili și articole pirotehnice fără autorizare;
- droguri, substanțe psihoactive, medicamente eliberate pe bază de rețetă și suplimente neautorizate;
- produse contrafăcute, copii pirat de software, filme sau jocuri;
- animale sălbatice protejate și orice animal vândut cu încălcarea legislației sanitar-veterinare;
- documente oficiale, conturi, date personale, bunuri furate sau a căror proveniență nu poate fi dovedită;
- servicii cu caracter sexual, jocuri de noroc neautorizate, scheme piramidale și „oportunități de câștig” înșelătoare;
- orice alt bun sau serviciu a cărui comercializare este interzisă de legea română.

## 5. Mesaje, oferte și tranzacții

- Comunicarea dintre cumpărător și vânzător se face prin chatul din aplicație. Poți trimite oferte de preț dacă vânzătorul acceptă oferte; o ofertă expiră după **48 de ore** dacă nu primește răspuns.
- Acceptarea unei oferte marchează anunțul ca **rezervat** pentru cumpărătorul respectiv, dar nu reprezintă un contract încheiat prin SeVinde. Condițiile finale (predare, plată, garanție) se stabilesc direct între părți.
- Nu folosi chatul pentru spam, publicitate, hărțuire sau pentru a cere date bancare, coduri primite prin SMS ori parole.

## 6. Conduita utilizatorilor

Este interzis să:

- publici conținut fals, ofensator, discriminatoriu, obscen sau care încalcă drepturile altor persoane (inclusiv drepturi de autor și mărci);
- încerci să induci în eroare alți utilizatori sau să obții plăți în avans pentru produse inexistente;
- colectezi datele altor utilizatori în alte scopuri decât tranzacția discutată;
- folosești roboți, scripturi sau alte mijloace automate pentru a accesa Platforma ori pentru a ocoli limitele și verificările de securitate.

## 7. Moderare și sancțiuni

Orice utilizator poate raporta un anunț (țeapă, produs interzis, duplicat, categorie greșită sau alt motiv). Echipa SeVinde analizează rapoartele și poate, fără notificare prealabilă, să elimine anunțuri, să suspende funcționalități sau să blocheze conturile care încalcă acești termeni sau legea. În cazuri grave, sesizăm autoritățile competente și le punem la dispoziție informațiile cerute legal.

## 8. Răspundere

Platforma este oferită „ca atare”. Depunem eforturi rezonabile pentru funcționarea continuă și sigură a serviciului, dar nu putem garanta lipsa întreruperilor sau a erorilor. SeVinde nu răspunde pentru prejudiciile rezultate din tranzacțiile dintre utilizatori, din conținutul publicat de aceștia sau din întâlnirile dintre ei. Răspunderea fiecărui utilizator pentru conținutul publicat și pentru propriile tranzacții îi aparține în exclusivitate.

## 9. Datele personale

Prelucrăm datele tale personale conform Regulamentului (UE) 2016/679 (GDPR) și legislației române aplicabile. Detaliile se găsesc în [Politica de confidențialitate](privacy).

## 10. Modificarea termenilor

Putem actualiza acești termeni pentru a reflecta schimbări ale serviciului sau ale legii. Versiunea în vigoare este întotdeauna cea publicată pe această pagină, cu data ultimei actualizări. Modificările importante îți vor fi aduse la cunoștință prin aplicație sau prin email înainte de a intra în vigoare.

## 11. Legea aplicabilă și litigii

Acești termeni sunt guvernați de legea română. Orice neînțelegere se va încerca a fi soluționată pe cale amiabilă; în caz contrar, competența aparține instanțelor române. Consumatorii se pot adresa și Autorității Naționale pentru Protecția Consumatorilor (ANPC) sau platformei europene de soluționare online a litigiilor (SOL).

## 12. Contact

Pentru întrebări legate de acești termeni ne poți scrie la **contact@sevinde.ro**.
`

const privacyBody = `# Politica de confidențialitate

*Ultima actualizare: 1 octombrie 2026*

Protecția datelor tale este importantă pentru noi. Această politică explică ce date personale prelucrează **SeVinde** atunci când folosești aplicația și site-ul, de ce le prelucrăm, cât timp le păstrăm și ce drepturi ai, în conformitate cu **Regulamentul (UE) 2016/679 privind protecția datelor (GDPR)** și cu Legea nr. 190/2018.

## 1. Operatorul de date

Operatorul datelor este SeVinde, care poate fi contactat la **privacy@sevinde.ro**. Pentru orice solicitare privind datele personale, folosește această adresă.

## 2. Ce date prelucrăm

- **Date de cont:** nume, adresă de email, număr de telefon, parolă (stocată exclusiv sub formă criptată, ireversibil), fotografie de profil și descriere, dacă le adaugi.
- **Date de localizare:** localitatea și, opțional, zona sau coordonatele aproximative pe care le alegi pentru anunțuri și pentru căutarea în apropiere. Nu urmărim locația dispozitivului în fundal.
- **Conținutul publicat:** anunțuri, fotografii, prețuri, specificații, recenzii și rapoarte.
- **Comunicări:** mesajele și ofertele schimbate prin chat cu alți utilizatori.
- **Date de utilizare:** anunțuri favorite, căutări salvate și alerte, notificări, numărul de vizualizări ale anunțurilor.
- **Date tehnice și de securitate:** adresa IP, tipul dispozitivului și al browserului (user agent), jurnale de autentificare și rezultatul verificării captcha (Google reCAPTCHA), folosite pentru prevenirea fraudelor și a abuzurilor.

## 3. Scopurile și temeiurile prelucrării

| Scop | Temei legal (art. 6 GDPR) |
|---|---|
| Crearea și administrarea contului, publicarea anunțurilor, chatul și ofertele | executarea contractului – lit. (b) |
| Afișarea datelor de contact către alți utilizatori autentificați interesați de anunțurile tale | executarea contractului – lit. (b) |
| Securitate, prevenirea fraudelor, spamului și a conturilor false (inclusiv captcha și limitarea numărului de cereri) | interes legitim – lit. (f) |
| Moderarea anunțurilor și soluționarea rapoartelor | interes legitim – lit. (f) și obligații legale – lit. (c) |
| Notificări despre mesaje, oferte și alerte pentru căutările salvate | executarea contractului – lit. (b); poți dezactiva alertele oricând |
| Răspunsul la solicitările autorităților | obligație legală – lit. (c) |

Nu folosim datele tale pentru decizii bazate exclusiv pe prelucrare automată care să producă efecte juridice asupra ta și **nu vindem datele personale** către terți.

## 4. Cine are acces la date

- **Alți utilizatori** văd profilul tău public (nume, localitate, fotografie, rating, anunțuri active) și, după autentificare, numărul de telefon asociat anunțurilor tale.
- **Furnizori de servicii** care ne ajută să operăm Platforma (găzduire, stocarea fișierelor, trimiterea emailurilor, Google reCAPTCHA), pe baza unor contracte care îi obligă să protejeze datele și să le folosească doar conform instrucțiunilor noastre.
- **Autorități publice**, doar atunci când legea ne obligă.

Unii furnizori (de exemplu Google) pot prelucra date în afara Spațiului Economic European; în aceste cazuri transferul se face pe baza clauzelor contractuale standard aprobate de Comisia Europeană sau a altor garanții adecvate.

## 5. Cât timp păstrăm datele

- Datele contului: cât timp contul este activ. După ștergerea contului, datele sunt anonimizate sau șterse în cel mult 30 de zile, cu excepția celor pe care trebuie să le păstrăm legal.
- Anunțurile expirate sau șterse: până la 6 luni, pentru soluționarea eventualelor reclamații.
- Mesajele din chat: cât timp există conversația și contul cel puțin al unuia dintre participanți.
- Jurnalele de securitate: până la 12 luni.

## 6. Drepturile tale

Conform GDPR, ai dreptul:

- de **acces** la datele tale și de a primi o copie a acestora;
- la **rectificarea** datelor inexacte (majoritatea le poți modifica direct din profil);
- la **ștergerea** datelor („dreptul de a fi uitat”);
- la **restricționarea** prelucrării;
- la **portabilitatea** datelor furnizate de tine;
- de a te **opune** prelucrărilor bazate pe interes legitim;
- de a-ți **retrage consimțământul**, acolo unde prelucrarea se bazează pe acesta, fără a afecta legalitatea prelucrării anterioare.

Pentru exercitarea drepturilor scrie-ne la **privacy@sevinde.ro**; îți răspundem în cel mult o lună. Ai și dreptul de a depune o plângere la **Autoritatea Națională de Supraveghere a Prelucrării Datelor cu Caracter Personal (ANSPDCP)**, B-dul G-ral. Gheorghe Magheru 28-30, București, www.dataprotection.ro.

## 7. Securitatea datelor

Folosim conexiuni criptate (HTTPS), parole stocate cu algoritmi de hashing, acces restricționat la date pentru personalul autorizat și copii de siguranță. Niciun sistem nu este însă complet sigur: folosește o parolă unică și nu o comunica nimănui.

## 8. Cookie-uri și stocare locală

Aplicația și site-ul folosesc stocarea locală a dispozitivului doar pentru funcții esențiale (păstrarea sesiunii de autentificare și a preferințelor). Google reCAPTCHA poate plasa propriile cookie-uri, necesare protecției împotriva abuzurilor. Nu folosim cookie-uri de publicitate.

## 9. Minori

Platforma nu se adresează copiilor sub 16 ani. Dacă afli că un minor ne-a furnizat date fără acordul părinților, contactează-ne și le vom șterge.

## 10. Modificări

Putem actualiza această politică; versiunea curentă este publicată întotdeauna pe această pagină, iar modificările semnificative îți vor fi comunicate în aplicație sau prin email.
`

const helpBody = `# Ajutor

Aici găsești răspunsuri la cele mai frecvente întrebări despre SeVinde. Dacă nu găsești ce cauți, scrie-ne la **contact@sevinde.ro**.

## Cont

### Cum îmi creez un cont?
Apasă **Cont → Înregistrare**, completează numele, emailul, telefonul și o parolă de cel puțin 8 caractere. Contul îți permite să publici anunțuri, să salvezi favorite și să discuți cu vânzătorii.

### Am uitat parola. Ce fac?
Pe ecranul de autentificare apasă **Ai uitat parola?** și introdu adresa de email. Vei primi un link de resetare valabil o perioadă limitată.

## Publicarea anunțurilor

### Cum public un anunț?
1. Apasă butonul **Adaugă anunț**.
2. Alege categoria și subcategoria potrivită.
3. Scrie un titlu clar (marcă, model, stare) și o descriere sinceră, cu defectele, dacă există.
4. Adaugă până la 10 fotografii (JPG, PNG sau WEBP, maximum 8 MB fiecare). Prima fotografie devine coperta anunțului.
5. Stabilește prețul, moneda (lei sau euro), starea produsului și dacă accepți oferte.
6. Verifică localitatea și apasă **Publică**.

Anunțul rămâne activ 60 de zile. Îl poți edita, marca drept vândut sau șterge oricând din **Anunțurile mele**.

### De ce nu apare anunțul meu?
Unele anunțuri sunt verificate de echipa de moderare înainte de publicare. De asemenea, anunțurile care încalcă [Termenii și condițiile](terms) pot fi eliminate. Dacă anunțul a expirat, îl poți reactiva din contul tău.

### Cum fac fotografii bune?
Fotografiază produsul la lumină naturală, pe un fundal simplu, din mai multe unghiuri. Include etichete, numere de serie (parțial acoperite) și eventualele defecte – anunțurile cu fotografii reale se vând mai repede.

## Captcha

### De ce mi se cere să confirm că nu sunt robot?
Folosim Google reCAPTCHA la înregistrare, la publicarea anunțurilor și la alte acțiuni sensibile, ca să oprim conturile false și spamul. De cele mai multe ori verificarea este invizibilă; uneori ți se poate cere să alegi niște imagini.

### Verificarea captcha eșuează mereu. Ce pot face?
- Asigură-te că ai o conexiune stabilă la internet și că data și ora telefonului sunt corecte.
- Dezactivează temporar VPN-ul sau blocantele de reclame, care pot împiedica încărcarea verificării.
- Actualizează aplicația la ultima versiune și încearcă din nou după câteva minute.

## Oferte și negociere

### Cum fac o ofertă?
Pe pagina anunțului apasă **Fă o ofertă** (disponibil doar dacă vânzătorul acceptă oferte) și introdu suma. Oferta apare în conversația cu vânzătorul.

### Ce se întâmplă după ce trimit o ofertă?
Vânzătorul o poate **accepta**, **refuza** sau poate trimite o **contraofertă**. Dacă nu răspunde în 48 de ore, oferta expiră. O ofertă nouă trimisă de tine o înlocuiește pe cea anterioară.

### Ce înseamnă „Rezervat”?
Când vânzătorul acceptă o ofertă, anunțul devine rezervat pentru cumpărătorul respectiv. Stabiliți apoi în chat detaliile predării și plății. După finalizare, vânzătorul marchează anunțul ca vândut și vă puteți lăsa recenzii reciproc.

## Siguranța la întâlnire

- Întâlnește-te într-un loc public, aglomerat și bine luminat (de exemplu un centru comercial sau o stație de metrou), de preferat ziua.
- Mergi însoțit sau spune unui prieten unde și cu cine te întâlnești.
- Verifică produsul cu atenție înainte de plată: pornește aparatele, verifică seria, accesoriile și eventualele blocări de cont (iCloud, Google).
- Pentru sume mari, preferă plata prin transfer bancar făcută pe loc sau întâlnirea la bancă; numără banii primiți și verifică bancnotele.
- Pentru imobiliare și autoturisme, verifică actele de proprietate și identitatea vânzătorului înainte de orice avans.

### Cum recunosc o țeapă?
- **Nu plăti niciodată în avans** pentru un produs pe care nu l-ai văzut, mai ales prin servicii de transfer de bani sau vouchere.
- Nu da clic pe linkuri primite de la necunoscuți care pretind că sunt „plata prin curier” sau „confirmarea tranzacției” și **nu introduce niciodată datele cardului** pentru a „primi” bani.
- Nu comunica parole, coduri primite prin SMS sau datele de autentificare.
- Ferește-te de prețuri mult sub valoarea pieței și de vânzătorii care insistă să continuați discuția în afara aplicației.

## Raportare

### Cum raportez un anunț suspect?
Pe pagina anunțului apasă **Raportează** și alege motivul: țeapă, produs interzis, anunț duplicat, categorie greșită sau alt motiv. Adaugă detalii care ne ajută să verificăm. Raportarea este confidențială – autorul anunțului nu află cine l-a raportat.

### Ce se întâmplă după raportare?
Echipa de moderare analizează raportul, de regulă în 24 de ore. Dacă anunțul încalcă regulile, este eliminat, iar contul autorului poate fi blocat. În cazul unei fraude, depune și o plângere la poliție și păstrează conversațiile ca dovadă.

### Cum blochez un utilizator care mă deranjează?
Din conversație sau din profilul utilizatorului poți opri comunicarea și ne poți raporta comportamentul abuziv la **contact@sevinde.ro**.
`

const aboutBody = `# Despre SeVinde

**SeVinde** este o platformă românească de anunțuri gratuite, gândită să facă vânzarea și cumpărarea între oameni simplă, rapidă și sigură. Fie că vrei să scapi de lucrurile pe care nu le mai folosești, fie că îți cauți un telefon, o bicicletă, o mașină sau o chirie, la SeVinde găsești oferte din orașul tău și din toată țara.

## Ce ne propunem

- **Simplitate:** un anunț se publică în câteva minute, direct de pe telefon, cu fotografii, preț și localitate.
- **Aproape de tine:** căutarea după oraș și distanță îți arată mai întâi ofertele din vecinătate, ca să poți vedea produsul înainte să-l cumperi.
- **Negociere corectă:** chat integrat și oferte de preț cu răspuns clar – acceptată, refuzată sau contraofertă.
- **Încredere:** profiluri cu recenzii și rating, verificări anti-spam, raportarea rapidă a anunțurilor suspecte și o echipă de moderare care intervine când e nevoie.
- **Respect pentru date:** prelucrăm doar datele necesare funcționării serviciului, în conformitate cu GDPR. Detalii în [Politica de confidențialitate](privacy).

## Categorii

Pe SeVinde găsești anunțuri din auto, imobiliare, electronice, casă și grădină, modă, sport și hobby, locuri de muncă, servicii și multe altele, fiecare cu subcategorii care te ajută să ajungi rapid la ce cauți.

## Economie circulară

Fiecare obiect revândut este un obiect care nu ajunge la groapa de gunoi și unul care nu trebuie produs din nou. Credem că a da o a doua viață lucrurilor este bine pentru buzunar și pentru mediu.

## Contact

- Întrebări generale și sugestii: **contact@sevinde.ro**
- Protecția datelor personale: **privacy@sevinde.ro**

Îți mulțumim că folosești SeVinde!
`
