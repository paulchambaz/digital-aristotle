#import "/typ/template.typ": *

#show: report.with(
  title: [ Le verbe ],
  course: [ Grammaire latine ],
  university: [ Riemann & Goelzer ],
  reference: [ 05 ],
)

// Une ligne de tableau de conjugaison : bloc = temps, glose indicatif, glose subjonctif, lignes (personne, indicatif, subjonctif)
#let bloc(nom, gi, gs, rows) = {
  let out = (table.hline(stroke: .4pt), table.cell(colspan: 2)[*#nom*], gi, gs)
  // La personne occupe les deux premières colonnes.
  for r in rows { out += if r.len() == 3 { (table.cell(colspan: 2, r.at(0)), r.at(1), r.at(2)) } else { r } }
  out
}

#let conjtable(..blocs) = table(
  columns: (auto, auto, 1fr, 1fr),
  stroke: none,
  inset: (x: 6pt, y: 2.5pt),
  table.header([], [], [*Indicatif*], [*Subjonctif*]),
  ..blocs.pos().flatten(),
)

#sect(203) *Verbes transitifs et verbes intransitifs.* — En latin, comme en français, les verbes peuvent être _transitifs_ ou _intransitifs_.

Les verbes _transitifs_ sont ceux qui gouvernent l’accusatif.

- Ex. : J’aime mon père, _amo patrem_.

Les verbes _intransitifs_ sont ceux qui ne gouvernent pas l’accusatif.

- Ex. : Il me nuit, _mihi nocet_.

#sect(204) *Voix active. Voix passive.* — En latin, comme en français, on distingue :

1° L’_actif_ ou voix active : J’aime, _amo_.

2° Le _passif_ ou voix passive : Je suis aimé, _amor_.

#remarque[
I°. Les verbes intransitifs n’ont pas de _passif_. \ Ex. : _Noceo_, je nuis, n’a pas de passif.

II°. Le latin possède, outre l’actif et le passif, une troisième voix inconnue au français, la _voix déponente_. On en parlera plus tard.
]

#sect(205) *Gérondif. Supin.* — La voix active possède, en latin, des formes particulières qu’on appelle _gérondif_ et _supin_.

#sect(206) *Conjugaisons.* — Il y a en latin _quatre_ conjugaisons.

On les distingue par la forme de l’_infinitif_ actif.

- La première conjugaison a l’infin. act. en _āre_.
- La deuxième conjugaison a l’infin. act. en _ēre_ (e long).
- La troisième conjugaison a l’infin. act. en _ĕre_ (e bref).
- La quatrième conjugaison a l’infin. act. en _īre_.

[Nous donnons d’abord la conjugaison du verbe _sum_, je suis, qui ne se rattache à aucune des quatre conjugaisons.]

== VERBE _sum_, je suis.

#sect(207)

#conjtable(
  bloc([Présent], [Je suis], [Que je sois ou je serais], (
    ([S. 1], [_sum_], [_sim_]),
    ([S. 2], [_ĕs_], [_sis_]),
    ([S. 3], [_est_], [_sit_]),
    ([P. 1], [_sŭmŭs_], [_sīmŭs_]),
    ([P. 2], [_estis_], [_sitis_]),
    ([P. 3], [_sunt_], [_sint_]),
  )),
  bloc([Imparfait], [J’étais], [Que je fusse ou je serais], (
    ([S. 1], [_ĕram_], [_essem_ (moins bien _fōrem_)]),
    ([S. 2], [_ĕrās_], [_essēs_ (moins bien _fōrēs_)]),
    ([S. 3], [_ĕrat_], [_essēt_ (moins bien _fōret_)]),
    ([P. 1], [_ĕrāmŭs_], [_essēmŭs_]),
    ([P. 2], [_ĕrātis_], [_essētis_]),
    ([P. 3], [_ĕrant_], [_essent_ (moins bien _fōrent_)]),
  )),
  bloc([Futur], [Je serai], [], (
    ([S. 1], [_ĕrō_], []),
    ([S. 2], [_ĕris_], []),
    ([S. 3], [_ĕrit_], []),
    ([P. 1], [_ĕrĭmŭs_], []),
    ([P. 2], [_ĕrĭtis_], []),
    ([P. 3], [_ĕrunt_], []),
  )),
  bloc([Parfait ou passé], [Je fus ou j’ai été ou j’eus été], [Que j’aie été], (
    ([S. 1], [_fŭī_], [_fŭĕrim_]),
    ([S. 2], [_fŭistī_], [_fŭĕrīs_]),
    ([S. 3], [_fŭit_], [_fŭĕrit_]),
    ([P. 1], [_fŭĭmŭs_], [_fŭĕrīmŭs_]),
    ([P. 2], [_fŭistis_], [_fŭĕrītis_]),
    ([P. 3], [_fŭērunt_ (_fŭērē_)], [_fŭĕrint_]),
  )),
  bloc([Plus-que-parfait], [J’avais été], [Que j’eusse été ou j’aurais été], (
    ([S. 1], [_fŭĕram_], [_fŭissem_]),
    ([S. 2], [_fŭĕrās_], [_fŭissēs_]),
    ([S. 3], [_fŭĕrat_], [_fŭissēt_]),
    ([P. 1], [_fŭĕrāmŭs_], [_fŭissēmŭs_]),
    ([P. 2], [_fŭĕrātis_], [_fŭissētis_]),
    ([P. 3], [_fŭĕrant_], [_fŭissent_]),
  )),
  bloc([Futur antérieur], [J’aurai été], [], (
    ([S. 1], [_fŭĕrō_], []),
    ([S. 2], [_fŭĕris_], []),
    ([S. 3], [_fŭĕrit_], []),
    ([P. 1], [_fŭĕrīmŭs_], []),
    ([P. 2], [_fŭĕrītis_], []),
    ([P. 3], [_fŭĕrint_], []),
  )),
)

#table(
  columns: (1fr, 1fr, 1fr),
  stroke: (x, y) => (top: if y == 0 { .5pt }, bottom: if y == 0 { .5pt }),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Sois (maintenant)* \ S. 2 _ĕs_ \ P. 2 _estĕ_],
  [*Être* \ _essĕ_],
  [_N’existe pas._],
  [*Sois (plus tard)* \ S. 2 _ĕs_ ou _estō_ \ P. 2 _estĕ_ ou _estōtĕ_],
  [*Devoir être* \ _fōrĕ_ (invariable) ou _fūtūrum_, -am, -um (-ōs, -ās, -ă) _esse_ \ *Avoir été* \ _fuissĕ_],
  [*Destiné ou disposé à être, devant être* \ _fūtūrŭs_, -ă, -um],
)

// TODO-OCR p-117: « potuétam » lu sur l'image ; probablement potueram (écrit ici potuĕram)
#remarque[
I°. Le verbe _esse_ n’a ni gérondif ni supin.

II°. On conjugue sur le verbe _esse_ : 1° _Abesse_, être absent ; _parf._ _afui_ ; _inf. fut._ _afore_ ou _afuturum esse_ ; — _adesse_, être présent ; — _præesse_, être à la tête de ; — _obesse_, faire obstacle, nuire ; — _deesse_, faire défaut, manquer ; — _inesse_, être dans ; etc.

2° _Prodesse_, être utile, qui présente cette particularité que la première syllabe est _pro_ devant une consonne et _prod_ devant une voyelle.

- Ex. : _prosum_, _prodes_, _prodest_, _prosumus_, _prodestis_, _prosunt_.

3° _Posse_, pouvoir, dont la conjugaison est irrégulière :

- Ind. prés. : _possum_, _potes_, _potest_, _possumus_, _potestis_, _possunt_ (la première syllabe est _pot_ devant une voyelle, _pos_ devant _s_).
- Subj. prés. : _possim_, etc. — Subj. imparf. : _possem_, etc. — Infin. prés. : _posse_.
- Indic. imparf. : _poteram_, etc. — Indic. fut. : _potero_, etc.
- Indic. parf. : _potui_, etc., d’où régulièrement : _potuĕram_, _potuero_, _potuerim_, _potuissem_, _potuisse_.

Pas d’impératif ; pas d’infinitif futur ; pas de participe futur.
]

== PREMIÈRE CONJUGAISON

#sect(208)

#conjtable(
  bloc([Présent], [J’aime], [Que j’aime ou j’aimerais], (
    ([S. 1], [_ămō_], [_ămem_]),
    ([S. 2], [_amās_], [_amēs_]),
    ([S. 3], [_amat_], [_amĕt_]),
    ([P. 1], [_amāmŭs_], [_amēmŭs_]),
    ([P. 2], [_amātis_], [_amētis_]),
    ([P. 3], [_amant_], [_ament_]),
  )),
  bloc([Imparfait], [J’aimais], [Que j’aimasse ou j’aimerais], (
    ([S. 1], [_ămābam_], [_ămārem_]),
    ([S. 2], [_amābās_], [_amārēs_]),
    ([S. 3], [_amābat_], [_amārēt_]),
    ([P. 1], [_amābāmŭs_], [_amārēmŭs_]),
    ([P. 2], [_amābātis_], [_amārētis_]),
    ([P. 3], [_amābant_], [_amārent_]),
  )),
  bloc([Futur], [J’aimerai], [], (
    ([S. 1], [_ămābō_], []),
    ([S. 2], [_amābis_], []),
    ([S. 3], [_amābit_], []),
    ([P. 1], [_amābĭmŭs_], []),
    ([P. 2], [_amābĭtis_], []),
    ([P. 3], [_amābunt_], []),
  )),
  bloc([Parfait ou passé], [J’aimai ou j’ai aimé ou j’eus aimé], [Que j’aie aimé], (
    ([S. 1], [_ămāvī_], [_ămāvĕrim_ ou _amārim_]),
    ([S. 2], [_amāvistī_ ou _amāstī_], [_amāvĕris_ ou _amāris_]),
    ([S. 3], [_amāvit_], [_amāvĕrit_ ou _amārit_]),
    ([P. 1], [_amāvĭmŭs_], [_amāvĕrimŭs_ ou _amārimŭs_]),
    ([P. 2], [_amāvistis_ ou _amāstis_], [_amāvĕritis_ ou _amāritis_]),
    ([P. 3], [_amāvērunt_ (_amāvērē_) ou _amārunt_], [_amāvĕrint_ ou _amārint_]),
  )),
  bloc([Plus-que-parfait], [J’avais aimé], [Que j’eusse aimé ou j’aurais aimé], (
    ([S. 1], [_ămāvĕram_ ou _amāram_], [_amāvissem_ ou _amassem_]),
    ([S. 2], [_amāvĕrās_ ou _amārās_], [_amāvissēs_ ou _amassēs_]),
    ([S. 3], [_amāvĕrat_ ou _amārat_], [_amāvisset_ ou _amasset_]),
    ([P. 1], [_amāvĕrāmŭs_ ou _amārāmŭs_], [_amāvissēmŭs_ ou _amassēmŭs_]),
    ([P. 2], [_amāvĕrātis_ ou _amārātis_], [_amāvissētis_ ou _amassētis_]),
    ([P. 3], [_amāvĕrant_ ou _amārant_], [_amāvissent_ ou _amassent_]),
  )),
  bloc([Futur antérieur], [J’aurai aimé], [], (
    ([S. 1], [_ămāvĕrō_ ou _amārō_], []),
    ([S. 2], [_amāvĕris_ ou _amāris_], []),
    ([S. 3], [_amāvĕrit_ ou _amārit_], []),
    ([P. 1], [_amāvĕrīmŭs_ ou _amārīmŭs_], []),
    ([P. 2], [_amāvĕrītis_ ou _amārītis_], []),
    ([P. 3], [_amāvĕrint_ ou _amārint_], []),
  )),
)

#table(
  columns: (1fr, 1fr, 1fr),
  stroke: (x, y) => (top: if y == 0 { .5pt }, bottom: if y == 0 { .5pt }),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Aime (maintenant)* \ S. 2 _ămā_ \ P. 2 _amātĕ_],
  [*Aimer* \ _ămārĕ_],
  [*Aimant* \ _ămans_, gén. _amantis_],
  [*Aime (plus tard)* \ S. 2 _ămā_ ou _amātō_ \ P. 2 _amātĕ_ ou _amātōtĕ_],
  [*Devoir aimer* \ _ămātūrum_, -am, -um _esse_ \ *Avoir aimé* \ _amāvissĕ_ ou _amassĕ_],
  [*Destiné ou disposé à aimer, devant aimer* \ _ămātūrŭs_, -a, -um],
)

Le gérondif et le supin ont les formes suivantes :

*Gérondif.*

- Acc. (ad) _ămandum_, (pour) aimer ;
- Gén. _ămandī_, d’aimer ;
- Dat. _ămandō_, à aimer ;
- Abl. _ămandō_, par le fait d’aimer (en aimant).

*Supin.*

- 1 _ămātum_, aimer (pour aimer) ;
- 2 _ămātū_, à aimer.

On conjugue sur _amō_ les verbes suivants : _accūsāre_, accuser ; — _clāmāre_, crier ; — _fūgāre_, mettre en fuite ; — _jūdicāre_, juger ; — _laudāre_, louer ; — _narrāre_, raconter ; — _ornāre_, orner ; — _parāre_, préparer ; — _pugnāre_, combattre ; — _servāre_, conserver ; — _vītāre_, éviter ; — _vŏcāre_, appeler.

== DEUXIÈME CONJUGAISON

#sect(209)

#conjtable(
  bloc([Présent], [Je détruis], [Que je détruise ou je détruirais], (
    ([S. 1], [_dēlĕō_], [_dēleam_]),
    ([S. 2], [_dēlēs_], [_dēleās_]),
    ([S. 3], [_dēlet_], [_dēleat_]),
    ([P. 1], [_dēlēmŭs_], [_dēleāmŭs_]),
    ([P. 2], [_dēlētis_], [_dēleātis_]),
    ([P. 3], [_dēlent_], [_dēleant_]),
  )),
  bloc([Imparfait], [Je détruisais], [Que je détruisisse ou je détruirais], (
    ([S. 1], [_dēlēbam_], [_dēlērem_]),
    ([S. 2], [_dēlēbās_], [_dēlērēs_]),
    ([S. 3], [_dēlēbat_], [_dēlērēt_]),
    ([P. 1], [_dēlēbāmŭs_], [_dēlērēmŭs_]),
    ([P. 2], [_dēlēbātis_], [_dēlērētis_]),
    ([P. 3], [_dēlēbant_], [_dēlērent_]),
  )),
  bloc([Futur], [Je détruirai], [], (
    ([S. 1], [_dēlēbō_], []),
    ([S. 2], [_dēlēbis_], []),
    ([S. 3], [_dēlēbit_], []),
    ([P. 1], [_dēlēbĭmŭs_], []),
    ([P. 2], [_dēlēbĭtis_], []),
    ([P. 3], [_dēlēbunt_], []),
  )),
  bloc([Parfait ou passé], [Je détruisis ou j’ai détruit ou j’eus détruit], [Que j’aie détruit], (
    ([S. 1], [_dēlēvī_], [_dēlēvĕrim_]),
    ([S. 2], [_dēlēvistī_], [_dēlēvĕris_]),
    ([S. 3], [_dēlēvit_], [_dēlēvĕrit_]),
    ([P. 1], [_dēlēvĭmŭs_], [_dēlēvĕrimŭs_]),
    ([P. 2], [_dēlēvistis_], [_dēlēvĕritis_]),
    ([P. 3], [_dēlēvērunt_ (_dēlēvērē_)], [_dēlēvĕrint_]),
  )),
  bloc([Plus-que-parfait], [J’avais détruit], [Que j’eusse détruit ou j’aurais détruit], (
    ([S. 1], [_dēlēvĕram_], [_dēlēvissem_]),
    ([S. 2], [_dēlēvĕrās_], [_dēlēvissēs_]),
    ([S. 3], [_dēlēvĕrat_], [_dēlēvissēt_]),
    ([P. 1], [_dēlēvĕrāmŭs_], [_dēlēvissēmŭs_]),
    ([P. 2], [_dēlēvĕrātis_], [_dēlēvissētis_]),
    ([P. 3], [_dēlēvĕrant_], [_dēlēvissent_]),
  )),
  bloc([Futur antérieur], [J’aurai détruit], [], (
    ([S. 1], [_dēlēvĕrō_], []),
    ([S. 2], [_dēlēvĕris_], []),
    ([S. 3], [_dēlēvĕrit_], []),
    ([P. 1], [_dēlēvĕrīmŭs_], []),
    ([P. 2], [_dēlēvĕrītis_], []),
    ([P. 3], [_dēlēvĕrint_], []),
  )),
)

// TODO-OCR p-121: impératif futur 2e pers. plur. lu « dēlēlĕ ou delētōtĕ » ; forme probable dēlētĕ ou dēlētōtĕ, à vérifier
#table(
  columns: (1fr, 1fr, 1fr),
  stroke: (x, y) => (top: if y == 0 { .5pt }, bottom: if y == 0 { .5pt }),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Détruis (maintenant)* \ S. 2 _dēlĕ_ \ P. 2 _dēlētĕ_],
  [*Détruire* \ _dēlĕrĕ_],
  [*Détruisant* \ _dēlens_, gén. _dēlentis_],
  [*Détruis (plus tard)* \ S. 2 _dēlĕ_ ou _dēlētō_ \ P. 2 _dēlētĕ_ ou _dēlētōtĕ_],
  [*Devoir détruire* \ _dēlētūrum_, -am, -um _esse_ \ *Avoir détruit* \ _dēlēvissĕ_],
  [*Destiné ou disposé à détruire, devant détruire* \ _dēlētūrŭs_, -a, -um],
)

Le gérondif et le supin ont les formes suivantes :

*Gérondif.*

- Acc. (ad) _dēlendum_, (pour) détruire ;
- Gén. _dēlendī_, de détruire ;
- Dat. _dēlendō_, à détruire ;
- Abl. _dēlendō_, par le fait de détruire (en détruisant).

*Supin.*

- 1 _dēlētum_, détruire (pour détruire) ;
- 2 _dēlētū_, à détruire.

On conjugue sur _dēlĕō_ les verbes suivants :

1° _Implēre_ (_implēvī_, _implētum_), remplir ; — _flēre_ (_flēvī_, _flētum_), pleurer.

2° _Monēre_ (_monŭī_, _monĭtum_), avertir ; — _habēre_ (_habŭī_, _habĭtum_), avoir ; — _debēre_ (_debŭī_, _debĭtum_), devoir ; — _placēre_ (_placŭī_, _placĭtum_), plaire.

== TROISIÈME CONJUGAISON

#sect(210)

=== PREMIER TYPE. — Verbe _lĕgō_, je lis.

#conjtable(
  bloc([Présent], [Je lis], [Que je lise ou je lirais], (
    ([S. 1], [_lĕgō_], [_lĕgam_]),
    ([S. 2], [_legis_], [_legās_]),
    ([S. 3], [_legit_], [_legat_]),
    ([P. 1], [_legimŭs_], [_legāmŭs_]),
    ([P. 2], [_legitis_], [_legātis_]),
    ([P. 3], [_legunt_], [_legant_]),
  )),
  bloc([Imparfait], [Je lisais], [Que je lusse ou je lirais], (
    ([S. 1], [_lĕgēbam_], [_lĕgĕrem_]),
    ([S. 2], [_legēbās_], [_legĕrēs_]),
    ([S. 3], [_legēbat_], [_legĕret_]),
    ([P. 1], [_legēbāmŭs_], [_legĕrēmŭs_]),
    ([P. 2], [_legēbātis_], [_legĕrētis_]),
    ([P. 3], [_legēbant_], [_legĕrent_]),
  )),
  bloc([Futur], [Je lirai], [], (
    ([S. 1], [_lĕgam_], []),
    ([S. 2], [_legēs_], []),
    ([S. 3], [_leget_], []),
    ([P. 1], [_legēmŭs_], []),
    ([P. 2], [_legētis_], []),
    ([P. 3], [_legent_], []),
  )),
  bloc([Parfait ou passé], [Je lus ou j’ai lu ou j’eus lu], [Que j’aie lu], (
    ([S. 1], [_lēgī_], [_lĕgĕrim_]),
    ([S. 2], [_legistī_], [_legĕris_]),
    ([S. 3], [_legit_], [_legĕrit_]),
    ([P. 1], [_legimŭs_], [_legĕrimŭs_]),
    ([P. 2], [_legistis_], [_legĕritis_]),
    ([P. 3], [_legērunt_ (_legērē_)], [_legĕrint_]),
  )),
  bloc([Plus-que-parfait], [J’avais lu], [Que j’eusse lu ou j’aurais lu], (
    ([S. 1], [_lĕgĕram_], [_legissem_]),
    ([S. 2], [_legĕrās_], [_legissēs_]),
    ([S. 3], [_legĕrat_], [_legissēt_]),
    ([P. 1], [_legĕrāmŭs_], [_legissēmŭs_]),
    ([P. 2], [_legĕrātis_], [_legissētis_]),
    ([P. 3], [_legĕrant_], [_legissent_]),
  )),
  bloc([Futur antérieur], [J’aurai lu], [], (
    ([S. 1], [_lĕgĕrō_], []),
    ([S. 2], [_legĕris_], []),
    ([S. 3], [_legĕrit_], []),
    ([P. 1], [_legĕrīmŭs_], []),
    ([P. 2], [_legĕrītis_], []),
    ([P. 3], [_legĕrint_], []),
  )),
)

#table(
  columns: (1fr, 1fr, 1fr),
  stroke: (x, y) => (top: if y == 0 { .5pt }, bottom: if y == 0 { .5pt }),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Lis (maintenant)* \ S. 2 _lĕgĕ_ \ P. 2 _legitĕ_],
  [*Lire* \ _lĕgĕrĕ_],
  [*Lisant* \ _legens_, gén. _legentis_],
  [*Lis (plus tard)* \ S. 2 _lĕgĕ_ ou _legitō_ \ P. 2 _legitĕ_ ou _legitōtĕ_],
  [*Devoir lire* \ _lectūrum_, -am, -um _esse_ \ *Avoir lu* \ _legissĕ_],
  [*Destiné ou disposé à lire, devant lire* \ _lectūrŭs_, -a, -um],
)

Le gérondif et le supin ont les formes suivantes :

*Gérondif.*

- Acc. (ad) _legendum_, (pour) lire ;
- Gén. _legendī_, de lire ;
- Dat. _legendō_, à lire ;
- Abl. _legendō_, par le fait de lire (en lisant).

*Supin.*

- 1 _lectum_, lire (pour lire) ;
- 2 _lectū_, à lire.

On conjugue sur _lĕgō_ les verbes suivants : _dīrŭĕre_ (_dīrŭī_, _dīrŭtum_), jeter bas, détruire ; — _statŭĕre_ (_statŭī_, _statūtum_), résoudre, décider ; — _ĕmĕre_ (_ēmī_, _emptum_), acheter ; — _scribĕre_ (_scripsī_, _scriptum_), écrire.

#sect(211) Un certain nombre de verbes de la troisième conjugaison s’écartent de la conjugaison de _lĕgō_ en ce qu’ils intercalent un _i_ :

1° À la 1re pers. sing. et à la 3e pers. plur. de l’indicatif présent ;

2° À toutes les personnes de l’imparfait de l’indicatif, du futur, du présent du subjonctif.

#conjtable(
  bloc([Présent], [Je prends], [Que je prenne ou je prendrais], (
    ([S. 1], [_cāpiō_], [_cāpiam_]),
    ([S. 2], [_capis_], [_capiās_]),
    ([S. 3], [_capit_], [_capiat_]),
    ([P. 1], [_capimŭs_], [_capiāmŭs_]),
    ([P. 2], [_capitis_], [_capiātis_]),
    ([P. 3], [_capiunt_], [_capiant_]),
  )),
  bloc([Imparfait], [Je prenais], [Que je prisse ou je prendrais], (
    ([S. 1], [_capiēbam_], [_cāpĕrem_]),
    ([S. 2], [_capiēbās_], [_capĕrēs_]),
    ([S. 3], [_capiēbat_], [_capĕret_]),
    ([P. 1], [_capiēbāmŭs_], [_capĕrēmŭs_]),
    ([P. 2], [_capiēbātis_], [_capĕrētis_]),
    ([P. 3], [_capiēbant_], [_capĕrent_]),
  )),
  bloc([Futur], [Je prendrai], [], (
    ([S. 1], [_cāpiam_], []),
    ([S. 2], [_capiēs_], []),
    ([S. 3], [_capiēt_], []),
    ([P. 1], [_capiēmŭs_], []),
    ([P. 2], [_capiētis_], []),
    ([P. 3], [_capient_], []),
  )),
  bloc([Parfait], [Je pris ou j’ai pris ou j’eus pris], [Que j’aie pris], (
    ([S. 1], [_cēpī_, etc.], [_cĕpĕrim_, etc.]),
    ([P. 1], [_cēpĭmŭs_, etc.], [_cĕpĕrimŭs_, etc.]),
  )),
  bloc([Plus-que-parfait], [J’avais pris], [Que j’eusse pris ou j’aurais pris], (
    ([S. 1], [_cēpĕram_, etc.], [_cēpissem_, etc.]),
    ([P. 1], [_cēpĕrāmŭs_, etc.], [_cēpissēmŭs_, etc.]),
  )),
  bloc([Futur antérieur], [J’aurai pris], [], (
    ([S. 1], [_cēpĕrō_, etc.], []),
    ([P. 1], [_cēpĕrīmŭs_, etc.], []),
  )),
)

On conjugue sur _cāpĭō_ les verbes suivants : _facĕre_ (_făcĭō_, _fēcī_, _factum_), faire ; — _jăcĕre_ (_jăcĭō_, _jēcī_, _jactum_), jeter, lancer ; — _accipĕre_ (_accipĭō_, _accēpī_, _acceptum_), recevoir.

== SECOND TYPE — VERBE _căpĭō_, je prends

3° *Au participe présent et au gérondif.* Ces formes, caractérisées par un _i_, ressemblent, comme on le verra ci-après, aux formes correspondantes de la _quatrième_ conjugaison.

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [], [Prends (maintenant)], [Prendre], [Prenant],
  [S.], [2 _căpĕ_], [_căpĕre_], [_căpiens_, gén. _capientis_],
  [P.], [2 _căpĭte_], [], [],
  [], [Prends (plus tard)], [Devoir prendre \ _captūrum_, -am, -um _esse_], [Disposé à prendre, devant prendre \ _captūrus_, -a, -um],
  [S.], [2 _căpĕ_ ou _capītō_], [], [],
  [P.], [2 _căpĭte_ ou _capītōte_], [], [],
  [], [], [Avoir pris \ _cĕpissĕ_], [],
)

Le _gérondif_ et le _supin_ ont les formes suivantes :

#table(
  columns: (auto, 1fr, auto, 1fr),
  table.header([*Gérondif*], [], [*Supin*], []),
  [Acc.], [(ad) _căpiendum_, (pour) prendre ;], [1], [_captum_, prendre (pour prendre) ;],
  [Gén.], [_capiendī_, de prendre ;], [2], [_captū_, à prendre.],
  [Dat.], [_capiendō_, à prendre ;], [], [],
  [Abl.], [_capiendō_, par le fait de prendre (en prenant).], [], [],
)

#sect(212) *Quatrième conjugaison.*

// TODO-OCR p-126: troisième forme du titre de colonne lue « j’eus entendu » (OCR « j’ous »), à vérifier.
#table(
  columns: (auto, auto, 1fr, 1fr),
  align: (left, left, left, left),
  table.header([], [], [*Indicatif*], [*Subjonctif*]),
  table.cell(rowspan: 7)[_Présent_], [], [J’entends], [Que j’entende ou j’entendrais],
  [], [S. 1], [_audiō_], [_audiam_],
  [], [S. 2], [_audīs_], [_audiās_],
  [], [S. 3], [_audit_], [_audiat_],
  [], [P. 1], [_audīmus_], [_audiāmus_],
  [], [P. 2], [_audītis_], [_audiātis_],
  [], [P. 3], [_audiunt_], [_audiant_],

  table.cell(rowspan: 7)[_Imparfait_], [], [J’entendais], [Que j’entendisse ou j’entendrais],
  [], [S. 1], [_audiēbam_], [_audīrem_],
  [], [S. 2], [_audiēbās_], [_audīrēs_],
  [], [S. 3], [_audiēbat_], [_audīret_],
  [], [P. 1], [_audiēbāmus_], [_audīrēmus_],
  [], [P. 2], [_audiēbātis_], [_audīrētis_],
  [], [P. 3], [_audiēbant_], [_audīrent_],

  table.cell(rowspan: 7)[_Futur_], [], [J’entendrai], [],
  [], [S. 1], [_audiam_], [],
  [], [S. 2], [_audiēs_], [],
  [], [S. 3], [_audiet_], [],
  [], [P. 1], [_audiēmus_], [],
  [], [P. 2], [_audiētis_], [],
  [], [P. 3], [_audient_], [],

  table.cell(rowspan: 7)[_Parfait ou passé_], [], [J’entendis ou j’ai entendu ou j’eus entendu], [Que j’aie entendu],
  [], [S. 1], [_audīvī_], [_audīverim_ ou _audierim_],
  [], [S. 2], [_audīvistī_ ou _audistī_], [_audīveris_ ou _audieris_],
  [], [S. 3], [_audīvit_ (_audiit_)], [_audīverit_ ou _audierit_],
  [], [P. 1], [_audīvimus_], [_audīverimus_ ou _audierimus_],
  [], [P. 2], [_audīvistis_ ou _audistis_], [_audīveritis_ ou _audieritis_],
  [], [P. 3], [_audīvērunt_ (_audīvērē_) ou _audierunt_ (_audiērē_)], [_audīverint_ ou _audierint_],

  table.cell(rowspan: 7)[_Plus-que-parfait_], [], [J’avais entendu], [Que j’eusse entendu ou j’aurais entendu],
  [], [S. 1], [_audīveram_ ou _audieram_], [_audīvissem_ ou _audissem_],
  [], [S. 2], [_audīverās_ ou _audierās_], [_audīvissēs_ ou _audissēs_],
  [], [S. 3], [_audīverat_ ou _audierat_], [_audīvisset_ ou _audisset_],
  [], [P. 1], [_audīverāmus_ ou _audierāmus_], [_audīvissēmus_ ou _audissēmus_],
  [], [P. 2], [_audīverātis_ ou _audierātis_], [_audīvissētis_ ou _audissētis_],
  [], [P. 3], [_audīverant_ ou _audierant_], [_audīvissent_ ou _audissent_],

  table.cell(rowspan: 7)[_Futur antérieur_], [], [J’aurai entendu], [],
  [], [S. 1], [_audīverō_ ou _audierō_], [],
  [], [S. 2], [_audīveris_ ou _audieris_], [],
  [], [S. 3], [_audīverit_ ou _audierit_], [],
  [], [P. 1], [_audīverimus_ ou _audierimus_], [],
  [], [P. 2], [_audīveritis_ ou _audieritis_], [],
  [], [P. 3], [_audīverint_ ou _audierint_], [],
)

=== Verbe _audiō_, j’entends

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [], [Entends (maintenant)], [Entendre], [Entendant],
  [S.], [2 _audī_], [_audīre_], [_audiēns_, gén. _audientis_],
  [P.], [2 _audītē_], [], [],
  [], [Entends (plus tard)], [Devoir entendre \ _auditūrum_, -am, -um _esse_], [Disposé à entendre, devant entendre \ _auditūrus_, -a, -um],
  [S.], [2 _audī_ ou _audītō_], [], [],
  [P.], [2 _audītē_ ou _audītōte_], [], [],
  [], [], [Avoir entendu \ _audīvisse_ ou _audisse_], [],
)

Le _gérondif_ et le _supin_ ont les formes suivantes :

#table(
  columns: (auto, 1fr, auto, 1fr),
  table.header([*Gérondif*], [], [*Supin*], []),
  [Acc.], [(ad) _audiendum_, (pour) entendre ;], [1], [_auditum_, entendre (pour entendre) ;],
  [Gén.], [_audiendī_, d’entendre ;], [2], [_auditū_, à entendre.],
  [Dat.], [_audiendō_, à entendre ;], [], [],
  [Abl.], [_audiendō_, par le fait d’entendre (en entendant).], [], [],
)

On conjugue sur _audiō_ les verbes suivants : _dormīre_ (_dormiō_, _dormīvī_, _dormītum_), dormir ; — _lēnīre_ (_lēniō_, _lēnīvī_, _lēnītum_), adoucir ; _mollīre_ (_molliō_, _mollīvī_, _mollītum_), mollir, corrompre ; — _pūnīre_ (_pūniō_, _pūnīvī_, _pūnītum_), punir.

== Observations sur la formation des temps

#sect(213) Pour conjuguer un verbe latin, il faut connaître l’infinitif, le parfait et le supin. Pour conjuguer un verbe de la _troisième_ conjugaison, il faut connaître de plus la _première personne_ de l’indicatif présent, afin de savoir s’il se conjugue sur _lego_ ou sur _capio_.

#sect(214) Connaissant l’_infinitif_, il est aisé, dans la première, la seconde et la quatrième conjugaison, de former : le présent, l’imparfait et le futur de l’indicatif ; l’impératif ; le présent et l’imparfait du subjonctif ; le participe présent et le gérondif.

1° À un infinitif en _āre_ correspondent :
- un indicatif présent en _ō_, 2ᵉ pers. _ās_ ;
- — imparfait en _ābam_ ;
- — futur en _ābō_ ;
- un impératif en _ā_ ou en _ātō_ ;
- un subjonctif présent en _em_ ;
- — imparfait en _ārem_ ;
- un participe présent en _ans_ ;
- un gérondif en _andum_, _andī_, _andō_.

2° À un infinitif en _ēre_ correspondent :
- un indicatif présent en _ĕō_, 2ᵉ pers. _ēs_ ;
- — imparfait en _ēbam_ ;
- — futur en _ēbō_ ;
- un impératif en _ē_ ou en _ētō_ ;
- un subjonctif présent en _ĕam_ ;
- — imparfait en _ērem_ ;
- un participe présent en _ens_ ;
- un gérondif en _endum_, _endī_, _endō_.

3° À un infinitif en _īre_ correspondent :
- un indicatif présent en _iō_, 2ᵉ pers. _ĭs_ ;
- — imparfait en _iēbam_ ;
- — futur en _iam_ ;
- un impératif en _ī_ ou en _itō_ ;
- un subjonctif présent en _iam_ ;
- — imparfait en _īrem_ ;
- un participe présent en _iens_ ;
- un gérondif en _iendum_, _iendī_, _iendō_.

#sect(215) *Dans la troisième conjugaison :*

(a) À un infinitif en _ĕre_ correspondent toujours :
- un impératif en _ĕ_ ou en _ītō_ ;
- un subjonctif imparfait en _ĕrem_.

(b) À un indicatif présent en _ō_, 2ᵉ pers. _is_, correspondent :
- un indicatif imparfait en _ēbam_ ;
- — futur en _am_ ;
- un subjonctif présent en _am_ ;
- un participe présent en _ens_ ;
- un gérondif en _endum_, _endī_, _endō_.

À un indicatif présent en _iō_, 2ᵉ pers. _ĭs_, correspondent :
- un indicatif imparfait en _iēbam_ ;
- — futur en _iam_ ;
- un subjonctif présent en _iam_ ;
- un participe présent en _iens_ ;
- un gérondif en _iendum_, _iendī_, _iendō_.

#sect(216) *1ʳᵉ, 2ᵉ et 4ᵉ conjugaisons. — Parfait et supin.* Dans les verbes réguliers de la première, de la deuxième et de la quatrième conjugaison :
- À un infinitif en _āre_ correspondent un parfait en _āvī_ et un supin en _ātum_ ;
- — _ēre_ — _ēvī_ — _ētum_ ;
- — _īre_ — _īvī_ — _ītum_.

#sect(217) *3ᵉ conjugaison.* — Dans la _troisième_ conjugaison, on rencontre _quatre_ formes de parfaits :

*1° Parfaits à _redoublement_ :*
- _currere_, courir ; parf. _cucurri_.
- _poscere_, réclamer ; parf. _poposci_.

La voyelle du redoublement est _i_, _o_, _u_ quand, au présent, il y a _i_, _o_, _u_.
- Ex. : _discere_, apprendre ; parf. _didici_.
- _poscere_, réclamer ; parf. _poposci_.
- _pungere_, piquer ; parf. _pupugi_, etc.

La voyelle du redoublement est _e_ quand, au présent, il y a un _a_, un _æ_ ou un _e_.
- Ex. : _cadere_, tomber ; parf. _cecidi_.
- _cædere_, couper ; parf. _cecidi_.
- _tendere_, tendre ; parf. _tetendi_, etc.

Les composés (§§ 320 et suiv.) perdent en général le redoublement (1)#footnote[Les exceptions à cette règle seront mentionnées en leur lieu.].
- Ex. : _contendere_, s’efforcer ; parf. _contendi_.

*2° Parfaits en _i_ sans redoublement.*
La voyelle de l’avant-dernière syllabe est ordinairement _allongée_.
- Ex. : _ăgere_, mener ; parf. _ēgi_.
- _ĕmere_, acheter ; parf. _ēmi_.
- _fŏdere_, creuser ; parf. _fōdi_.
- _fŭgere_, fuir ; parf. _fūgi_, etc.

On voit qu’en pareil cas, _ă_ et _ĕ_ s’allongent en _ē_, _ŏ_ en _ō_, et enfin _ŭ_ en _ū_.

Cette règle n’est pas applicable aux verbes en _-uo_.
- Ex. : _acuere_, aiguiser ; parf. _acūi_.
- _minuere_, amoindrir ; parf. _minūi_, etc.

*3° Parfaits en _vi_ ou en _ui_.*
- Ex. : _crescere_, croître ; parf. _crēvi_.
- _alĕre_, nourrir ; parf. _alui_, etc.

On voit que, dans ces parfaits, _vi_ se place après une voyelle et _ui_ après une consonne.

*4° Parfaits en _si_.*
- Ex. : _carpere_, cueillir ; parf. _carpsi_.
- _dicere_, dire ; parf. _dixi_ (p. _dic_-_si_), etc.

#sect(218) Dans la troisième conjugaison, la plupart des verbes forment leur supin en _tum_.
- Ex. : _lego_, je lis ; supin _lectum_ (p. _leg_-_tum_).

Mais beaucoup d’autres verbes ont un supin en -sum.
- Ex. : _currere_, courir ; supin _cursum_.

#sect(219) Voici, d’ailleurs, par catégories de verbes, les principales formations du parfait et du supin dans la troisième conjugaison :

*1° Verbes en _-bo_ ou en _-po_.* — Les verbes en _-bo_ et en _-po_ ont régulièrement le parfait en _p_-si et le supin en _p_-tum (1)#footnote[On trouvera les exceptions aux règles données ici dans le tableau qui se trouve page 125 et suivantes.].
- Ex. : _scribo_, j’écris ; parfait _scripsi_ ; supin _scriptum_.
- _carpo_, je cueille ; parfait _carpsi_ ; supin _carptum_.

*2° Verbes en _-co_ ou _-quo_, en _-go_ ou _-guo_, en _-ho_.* — La plupart des verbes en _-co_ ou _-quo_, en _-go_ ou _-guo_ et en _-ho_ ont le parfait en _-si_ et le supin en _-tum_.
- _dico_, je dis ; parf. _dixi_ (p. _dic_-_si_) ; sup. _dictum_.
- _coquo_, je fais cuire ; parf. _coxi_ (p. _coq\[u\]_-_si_) ; sup. _coctum_.
- _rego_, je dirige ; parf. _rexi_ (p. _reg_-_si_) ; sup. _rectum_.
- _exstinguo_, j’éteins ; parf. _exstinxi_ ; sup. _exstinctum_ (p. _exsting\[u\]_-_si_).
- _traho_, je traîne ; parf. _traxi_ (p. _trah_-_si_) ; sup. _tractum_.

*3° Verbes en _-do_.* — Les verbes en _-do_ ont régulièrement le parfait en _-si_ et le supin en _-sum_ (le _d_ disparaît au parfait et au supin).
- Ex. : _claudo_, je ferme ; parf. _clausi_ ; supin _clausum_.

*4° Verbes en _-io_.* — Les verbes en _-io_ sont réguliers et se conjuguent comme _capio_.
- Ex. : _facio_, je fais ; parfait _fēci_ ; supin _factum_.

*5° Verbes en _-lo_.* — Les verbes en _-lo_ ont régulièrement le parfait en _-ui_ et le supin en _-tum_.
- Ex. : _alo_, je nourris ; parf. _alui_ ; supin _altum_.
- _consulo_, je veille sur ; parf. _consului_ ; supin _consultum_.

*6° Verbes en _-mo_.* — Les verbes en _-mo_ ont régulièrement le parfait en _-p_-si et le supin en _-p_-tum.
- Ex. : _sūmo_, je prends ; parf. _sumpsi_ ; sup. _sumptum_.
- _promo_, je tire au jour ; parf. _prompsi_ ; sup. _promptum_.

Quelques-uns (qui seront indiqués plus loin, § 228) ont le parfait en _-ui_, et le supin en _-itum_ (quand le supin est usité).
- Ex. : _vomo_, je vomis ; parfait _vomui_ ; supin _vomitum_.

*7° Verbes en _-no_.* — À l’exception de _cano_ (p. 126) et de _gigno_ (p. 128), les verbes en _-no_ ne conservent l’_n_ qu’au présent et aux temps qui en sont formés. Partout ailleurs _n_ disparaît.
- Ex. : _sino_, je permets ; parfait _sīvi_ ; supin _sītum_.

*8° Verbes en _-ro_.* — Parmi les verbes en _-ro_, il faut mettre à part _gero_ et _uro_, qui forment leur parfait et leur supin comme si le présent était _geso_ ou _uso_ :
- Ex. : _gero_, je porte ; parfait _gessi_ ; supin _gestum_.
- _uro_, je brûle ; parfait _ussi_ ; supin _ustum_.

Les autres verbes en _-ro_ ont, au parfait et au supin, des formes variées.

*9° Verbes en _-sco_.* — Parmi les verbes en _-sco_, les uns sont formés de verbes appartenant à la deuxième conjugaison, plus rarement de verbes appartenant à la première, à la troisième ou à la quatrième. Ils marquent le commencement de l’action signifiée par le verbe simple ; leur parfait est formé comme celui du verbe simple, et, pour la plupart, ils n’ont pas de supin.
- Ex. : _horrēre_, frissonner (parf. _horrui_) ; _perhorrēscere_, commencer à frissonner ; parfait _perhorrui_ ; pas de supin.
- _inveterāre_ (rare), rendre vieux ; _inveterascere_, devenir vieux ; parfait _inveteravi_ ; pas de supin.
- _gemere_, gémir (parfait _gemui_) ; _ingemiscere_, commencer à gémir ; parfait _ingemui_ ; pas de supin.
- _dormire_, dormir ; _obdormiscere_, commencer à dormir ; parfait _obdormivi_ ; pas de supin.

D’autres verbes en _-sco_ sont tirés d’adjectifs. Ils n’ont pas de supin ; la plupart n’ont pas de parfait, quelques-uns ont un parfait en _-ui_ (en supprimant devant _-ui_ le groupe _-sc_ du présent).
- Ex. : _percrebrescĕre_ (de _creber_), devenir fréquent ; parfait _percrebrui_.

Enfin, d’autres verbes en _-sco_ ne sont tirés ni d’un autre verbe ni d’un adjectif. Beaucoup de ces verbes n’ont pas de supin. Tous perdent le groupe _-sc_ en dehors du présent et des temps qui en sont formés.
- Ex. : _crescere_, croître ; parfait _crēvi_ ; pas de supin.

*10° Verbes en _-so_.* — Les verbes en _-so_ ont le parfait en _-i_.
- Ex. : _inviso_, je vais voir ; parfait _invisi_ ; pas de supin.

*11° Verbes en _-to_.* — Les verbes en _-to_ ne forment pas leur parfait ni leur supin d’après des règles fixes.
- _flecto_, je plie ; parfait _flexi_ ; supin _flexum_.
- _mitto_, j’envoie ; _misi_ ; _missum_.
- _necto_, je tresse ; pas de parfait ; _nexum_.
- _sisto_, je m’établis, je m’arrête ; _stiti_ ; _statum_.

*12° Verbes en _-uo_.* — Les verbes en _-uo_ ont le parfait en _-ui_ et le supin en _-ūtum_, quand il est usité.
- Ex. : _minuo_, je diminue ; parfait _minui_ ; supin _minutum_.

*13° Verbes en _-vo_.* — Les verbes en _-vo_ ont régulièrement le parfait en _i_. Au supin, le _v_ se change en _ū_.
- Ex. : _solvo_, je délie ; parfait _solvi_ ; supin _sōlūtum_.
- _volvo_, je roule ; parfait _volvi_ ; supin _vōlūtum_.

#sect(220) Connaissant le parfait (ou passé) de l’indicatif, on en tire aisément, dans les quatre conjugaisons :
- Le plus-q.-parf. de l’indicatif, en remplaçant _ī_ par _ĕram_ ;
- Le futur antérieur — _ī_ — _ĕrō_ ;
- Le parfait du subjonctif — _ī_ — _ĕrim_ ;
- Le plus-q.-parf. du subjonctif — _ī_ — _issem_ ;
- Le parfait de l’infinitif — _ī_ — _issĕ_.

#sect(221) Connaissant le supin, on en tire le participe futur en remplaçant _um_ par _ūrus_. Par là même on connaît l’infinitif futur, qui se compose de l’infinitif _esse_ et du participe futur.

== IRRÉGULARITÉS DANS LA FORMATION DU PARFAIT ET DU SUPIN

#sect(222) Un certain nombre de verbes de la première, de la deuxième ou de la quatrième conjugaison forment leur parfait comme s’ils étaient de la troisième conjugaison (§ 217). Certains d’entre eux ont aussi le supin en _-sum_ au lieu de l’avoir en _-tum_. De même, plusieurs verbes de la troisième conjugaison forment leur parfait et leur supin d’une façon plus ou moins irrégulière.

Voici la liste des principales irrégularités. On a eu soin de citer uniquement les formes qui se rencontrent le plus ordinairement chez les bons écrivains.

#remarque[Le _supin_ sera indiqué, non seulement dans les verbes où il se rencontre réellement#footnote[En fait, on ne rencontre le supin en _um_ que pour un très petit nombre de verbes latins, parce que le supin en _um_ ne s’emploie qu’après les verbes de mouvement (§ 237) et que le sens de beaucoup de verbes est tel, qu’on n’a jamais sans doute eu occasion de les employer au supin. Mais, quand le participe futur ou le participe passé se rencontre, on peut en conclure quelle devait être la forme du supin. — Quant au supin en _ū_, il est encore plus rare que le supin en _um_ (voy. § 238).], mais encore dans tous ceux où l’on trouve soit le _participe futur_ actif, soit le _participe passé_ passif. Là où le supin n’est pas indiqué, c’est qu’on ne rencontre ni le supin, ni le participe futur, ni le participe passé.]

#sect(223) *Première conjugaison.*

#table(
  columns: 4,
  table.header([*Indicatif présent*], [*Parfait*], [*Supin*], [*Infinitif*]),
  [_crĕpo_, je craque], [_crepŭi_], [], [_crĕpāre_],
  [d’où _incrĕpo_, je gronde], [_increpŭi_], [_increpĭtum_], [_incrĕpāre_],
  [_cŭbo_, je suis couché], [_cubŭi_], [_cubĭtum_], [_cubāre_],
  [_dō_, je donne qqch., je mets], [_dĕdi_], [_dătum_], [_dāre_],
  [_dŏmo_, je dompte], [_dŏmŭi_], [_dŏmĭtum_], [_dŏmāre_],
  [_jŭvo_, j’aide], [_jūvi_], [_jūtum_ (rare)], [_jŭvāre_#footnote[Le composé _adjŭvo_ préfère ordinairement son supin _adjūtum_ au simple _jŭvo_.]],
  [_lăvo_, je lave], [_lăvi_], [_lăvātum_ ou _lautum_#footnote[Le participe passé de _lăvo_ est _lautus_, qu’on écrit aussi _lōtus_.]], [_lăvāre_],
  [_mĭco_, je brille], [_mĭcŭi_], [], [_mĭcāre_#footnote[Le composé _dimĭco_, « je combats », est régulier : parf. _dimicāvi_, supin _dimicātum_.]],
  table.cell(colspan: 4)[_plĭco_, je plie (ne se trouve guère que dans les composés) :],
  [_explĭco_, je déplie, j’explique], [_explicāvi_ ou _explicŭi_], [_explicātum_ ou _explicĭtum_], [_explicāre_],
  [_implĭco_, je plie dans, j’entrelace], [_implicŭi_ ou _implicāvi_], [_implicātum_ ou _implicĭtum_], [_implicāre_],
  table.cell(colspan: 2)[_applĭco_, j’appuie contre, j’applique ; _supplĭco_, je supplie],
  table.cell(colspan: 2)[_sont réguliers_],
  [_pōtō_, je bois beaucoup], [_pōtāvi_], [_pōtum_#footnote[Mieux que _potātum_.]], [_pōtāre_],
  [_sĕco_, je coupe], [_sĕcŭi_], [_sectum_], [_sĕcāre_],
  [_sŏno_, je sonne ou résonne], [_sŏnŭi_], [_pas de supin_], [_sŏnāre_],
  [_stō_, je me tiens debout], [_stĕti_#footnote[_Stĕti_ dans les composés (sauf dans _circumsto_, parf. _circumsteti_).]], [_stātum_ (n’existe pas dans tous les composés)], [_stāre_],
  [_vĕto_, je défends], [_vētŭi_], [_vĕtĭtum_], [_vĕtāre_],
)

#remarque[_Nĕco_, je tue, est régulier dans la bonne langue. _Necui_ (Phèdre, IV, 19, 4) est rare au lieu de _necavi_.]

=== DEUXIÈME CONJUGAISON

#sect(224) Presque tous les verbes de la deuxième conjugaison ont le parfait en _-ui_ et le supin en _-ĭtum_. Le parfait régulier en _-ēvi_ et le supin en _-ētum_ ne se trouvent guère que dans les quatre verbes suivants :

#table(
  columns: 4,
  table.header([*Indicatif présent*], [*Parfait*], [*Supin*], [*Infinitif*]),
  [_dēleo_, je détruis], [_dēlēvi_], [_dēlētum_], [_dēlēre_],
  [_flĕo_, je pleure], [_flēvi_], [_flētum_], [_flēre_],
  [_implĕo_, je remplis (une capacité, un tonneau, etc.)], [_implēvi_], [_implētum_], [_implēre_],
  [_complĕo_, je remplis (un espace, un champ, etc.)], [_complēvi_], [_complētum_], [_complēre_],
)

Parmi les verbes irréguliers de cette conjugaison, on remarquera :

#table(
  columns: 4,
  table.header([*Indicatif présent*], [*Parfait*], [*Supin*], [*Infinitif*]),
  [_ăbŏlĕo_, j’abolis], [_abolēvi_], [_ăbŏlĭtum_], [_abolēre_],
  [_ardĕo_, je suis brûlant], [_arsi_], [_arsum_], [_ardēre_],
  [_augĕo_, j’augmente], [_auxi_], [_auctum_], [_augēre_],
  [_cavĕo_, je prends garde], [_cāvi_], [_cautum_], [_cavēre_],
  [_censĕo_, je suis d’avis], [_censŭi_], [_censum_], [_censēre_],
  // TODO-OCR p-137: note (1), « accīo » lu sur une image peu nette ; vérifier la forme du composé.
  [_ciĕo_, je mets en mouvement], [_cīvi_], [_cītum_], [_ciēre_#footnote[Les composés de _ciĕo_ suivent la quatrième conjugaison. Ex. : _accīo_, faire venir.]],
  [_docĕo_, j’enseigne], [_docŭi_], [_doctum_], [_docēre_],
  [_favĕo_, je favorise], [_fāvi_], [_fautum_], [_favēre_],
  [_fovĕo_, je réchauffe], [_fōvi_], [_fōtum_], [_fovēre_],
  [_fulgĕo_, je brille], [_fulsi_], [_pas de supin_], [_fulgēre_],
  [_haerĕo_, je suis arrêté], [_haesi_], [_haesum_], [_haerēre_],
  [_indulgĕo_, je suis indulgent], [_indulsi_], [_pas de supin_], [_indulgēre_],
  [_jubĕo_, j’ordonne], [_jussi_], [_jussum_], [_jubēre_],
  [_lucĕo_, je luis], [_luxi_], [_pas de supin_], [_lucēre_],
  [_lugĕo_, je suis en deuil], [_luxi_], [_pas de supin_], [_lugēre_],
  [_manĕo_, je demeure], [_mansi_], [_mansum_], [_manēre_],
  [_miscĕo_, je mêle], [_miscui_], [_mixtum_ ou _mistum_], [_miscēre_],
  [_mordĕo_, je mords], [_mŏmordi_], [_morsum_], [_mordēre_],
  [_mŏvĕo_, je remue], [_mōvi_], [_mōtum_], [_mŏvēre_],
  [_mulceo_, je caresse], [_mulsi_], [_mulsum_], [_mulcēre_#footnote[On emploie surtout dans le même sens le composé _permulceo_.]],
  [_pendĕo_, je suis suspendu], [_pependi_], [_pas de supin_], [_pendēre_#footnote[Le composé _impendeo_, « je suis suspendu sur, je menace », n’a ni parfait ni supin.]],
  [_prandĕo_, je déjeune], [_prandi_], [_pransum_], [_prandēre_],
  [_rīdĕo_, je ris], [_rīsi_], [_risum_], [_ridēre_],
  [_sedĕo_, je suis assis], [_sēdi_], [_sessum_], [_sedēre_#footnote[Les composés sont en _-sideo_, ex. : _obsideo_, j’assiège ; _possideo_, je possède ; mais on dit _circumsedeo_, je bloque.]],
  [_spondĕo_, je prends un engagement], [_spŏpondi_], [_sponsum_], [_spondēre_#footnote[D’où _respondeo_, je réponds, _respondi_, _responsum_, _respondēre_.]],
  [_suādĕo_, je conseille], [_suāsi_], [_suāsum_], [_suādēre_],
  [_tĕnĕo_, je tiens], [_tĕnŭi_], [_pas de supin_], [_tenēre_#footnote[D’où _retineo_, je retiens, _retinui_, _retentum_, _retinēre_.]],
  [_tergĕo_, j’essuie], [_tersi_], [_tersum_], [_tergēre_#footnote[On emploie surtout, dans le même sens, le composé _abstergeo_.]],
  [_tondĕo_, je tonds], [_tŏtondi_], [_tonsum_], [_tondēre_],
  [_torquĕo_, je fais tourner], [_torsi_], [_tortum_], [_torquēre_],
  [_torrĕo_, je dessèche], [_torrŭi_], [_tostum_], [_torrēre_],
  [_urgĕo_, je presse], [_ursi_], [_pas de supin_], [_urgēre_],
  [_vidĕo_, je vois], [_vidi_], [_visum_], [_vidēre_#footnote[Au passif _vidĕor_, je suis vu, et, plus souvent, je parais, je semble.]],
  [_vōvĕo_, je voue], [_vōvi_], [_vōtum_], [_vovēre_],
)

#sect(225) Beaucoup de verbes de la deuxième conjugaison, qui ont le parfait en _-ui_, n’ont pas de supin. Tels sont :

- _Lătēo_, je me cache ;
- _pătēo_, je m’étends ;
- _stŭdēo_, j’ai du zèle pour… ;
- _tīmēo_, je crains ;
- etc.

#sect(226) Un certain nombre de verbes de cette conjugaison n’ont ni parfait, ni supin. Tels sont :

- _Aveo_, je souhaite ;
- _immĭneo_, je suis suspendu sur, je menace ;
- _mæreo_, j’ai du chagrin ;
- _paveo_, j’ai peur ;
- _splendeo_, je resplendis, etc.

L’usage et le dictionnaire apprendront les autres.

=== TROISIÈME CONJUGAISON

#sect(227) Les verbes qui suivent forment leur parfait et leur supin comme les verbes de la 4e conjugaison.

#table(
  columns: 4,
  table.header([*Indicatif présent*], [*Parfait*], [*Supin*], [*Infinitif*]),
  [_arcesso_, je fais venir], [_arcessīvi_], [_arcessītum_], [_arcessĕre_],
  [_căpesso_, je prends on main], [_capessīvi_], [_capessītum_], [_capessĕre_],
  [_cŭpio_, je désire], [_cupīvi_], [_cupītum_], [_cupĕre_],
  [_lăcesso_, je harcèle], [_lacessīvi_], [_lacessītum_], [_lacessĕre_],
  [_pĕto_, je demande], [_petīvi_], [_petītum_], [_petĕre_],
  [_quaero_, je cherche], [_quaesīvi_], [_quaesītum_], [_quaerĕre_],
  [_săpio_, je suis sage], [_sapīvi_], [_pas de supin_], [_sapĕre_#footnote[Le composé _desipio_, je déraisonne, n’a pas de parfait.]],
  [_scisco_, je décide (peu usité)], [_scīvi_], [_scītum_], [_siscĕre_],
  [_conscisco_, je décide], [_conscīvi_], [_conscītum_], [_consciscĕre_],
  [_descisco_, je fais défection], [_descīvi_], [_descītum_], [_desciscĕre_],
  [_tĕro_, je broie], [_trīvi_], [_trītum_], [_terĕre_],
)

#sect(228) Voici d’autres verbes de la 3e conjugaison qui présentent diverses particularités.

#table(
  columns: 4,
  table.header([*Indicatif présent*], [*Parfait*], [*Supin*], [*Infinitif*]),
  [_abdo_, je cache], [_abdĭdi_], [_abdĭtum_], [_abdĕre_],
  [_abnuo_, je refuse], [_abnui_], [_pas de supin_], [_abnuĕre_],
  [_abscīdo_, je retranche], [_abscīdi_], [_abscīsum_], [_abscidĕre_],
  [_abscindo_, j’arrache], [_abscīdi_], [_abscissum_], [_abscindĕre_],
  [_absisto_, je m’éloigne], [_abstīti_], [_pas de supin_], [_absistĕre_],
  [_accendo_, j’enflamme], [_accendi_], [_accensum_], [_accendĕre_],
  [_accido_, je tombe sur], [_accidi_], [_pas de supin_], [_accidĕre_],
  [_accumbo_, je me couche (à table)], [_accubŭi_], [_accubĭtum_], [_accumbĕre_],
  [_addo_, j’ajoute], [_addĭdi_], [_addĭtum_], [_addĕre_],
  [_adimo_, j’ôte], [_adēmi_], [_ademptum_], [_adimĕre_],
  [_adolesco_, je grandis], [_adolēvi_], [_pas de supin_], [_adolescĕre_],
  [_agnosco_, je reconnais], [_agnōvi_], [_agnĭtum_], [_agnoscĕre_],
  [_ago_, je mène, ou je fais], [_ēgi_], [_actum_], [_agĕre_],
  [_allicio_, j’attire], [_allexi_], [_pas de supin_], [_allicĕre_],
  [_annuo_, j’accorde], [_annui_], [_pas de supin_], [_annuĕre_],
  [_aspicio_, je regarde], [_aspexi_], [_aspectum_], [_aspicĕre_#footnote[Conjuguez de même : _conspicio_, _despicio_, _inspicio_, _perspicio_, etc.]],
  [_assuesco_, je m’accoutume], [_assuēvi_], [_assuētum_], [_assuescĕre_],
  [_attingo_, je touche], [_attĭgi_], [_attactum_], [_attingĕre_],
  [_attollo_, j’élève], [_pas de parfait_], [_pas de supin_], [_attollĕre_],
  [_bibo_, je bois], [_bĭbi_], [_pas de supin_], [_bibĕre_],
  [_cado_, je tombe], [_cĕcĭdi_], [_cāsum_], [_cadĕre_#footnote[Les composés perdent le redoublement du parfait suivant la règle (§ 217, 1°) ; mais _recido_ (voy. ce verbe) est irrégulier. — Le supin manque dans la plupart des composés.]],
  [_caedo_, je coupe], [_cĕcĭdi_], [_caesum_], [_caedĕre_],
  [_cano_, je chante], [_cĕcĭni_], [_pas de supin_], [_canĕre_],
  [_cedo_, je me retire], [_cessi_], [_cessum_], [_cedĕre_],
  [_cerno_, je vois], [_pas de parfait_], [_pas de supin_], [_cernĕre_],
  [_cognosco_, je connais], [_cognōvi_], [_cognĭtum_], [_cognoscĕre_],
  [_cogo_, je force], [_cŏēgi_], [_coactum_], [_cogĕre_],
  [_colligo_, je rassemble], [_collēgi_], [_collectum_], [_colligĕre_#footnote[Ne pas confondre _colligĕre_ avec _calligāre_, « lier ensemble ».]],
  [_colo_, je cultive], [_colui_], [_cultum_], [_colĕre_],
  [_compingo_, j’assemble], [_compēgi_], [_compactum_], [_compingĕre_],
  [_concino_, je chante (avec d’autres)], [_concinui_], [_pas de supin_], [_concinĕre_],
  [_concutio_, je secoue fortement], [_concussi_], [_concussum_], [_concutĕre_],
  [_condo_, je fonde], [_condĭdi_], [_conditum_], [_condĕre_],
  [_consido_, je m’assieds], [_consēdi_], [_consessum_], [_considĕre_],
  [_consuesco_, je m’habitue], [_consuēvi_], [_consuētum_], [_consuescĕre_],
  [_contemno_, je méprise], [_contempsi_], [_contemptum_], [_contemnĕre_],
  [_contingo_, je touche], [_contigi_], [_contactum_], [_contingĕre_],
  [_contundo_, je frappe], [_contŭdi_], [_contūsum_], [_contundĕre_],
  [_credo_, je crois (croire)], [_crēdĭdi_], [_creditum_], [_credĕre_],
  [_cresco_, je croîs (croître)], [_crēvi_], [_pas de supin_], [_crescĕre_],
  [_curro_, je cours], [_cŭcurri_], [_cursum_], [_currĕre_#footnote[Par exception à la règle donnée § 217, 1°, les composés de _curro_ peuvent garder le redoublement au parfait. Ex. : _accurro_, j’accours, parf. _accŭcurri_ ou _accurri_.]],
  [_decerno_, je décide], [_decrēvi_], [_decrētum_], [_decernĕre_],
  [_dedo_, je livre], [_dedĭdi_], [_deditum_], [_dedĕre_],
  [_defendo_, je défends], [_defendi_], [_defensum_], [_defendĕre_],
  [_dego_, je mène], [_pas de parfait_], [_pas de supin_], [_degĕre_],
  [_deligo_, je choisis], [_delēgi_], [_delectum_], [_deligĕre_],
  [_demo_, j’ôte], [_dempsi_], [_demptum_], [_demĕre_],
  [_desino_, je cesse], [(_desii_) (§ 231, Rem. II)], [_desitum_], [_desinĕre_],
  [_diligo_, j’aime], [_dilexi_], [_dilectum_], [_diligĕre_],
  [_disco_, j’apprends], [_didici_], [_pas de supin_], [_discĕre_#footnote[Les composés gardent le redoublement du parfait.]],
  [_ĕdo_, je mange], [_ēdi_], [_ēsum_], [_edĕre_],
  [_ēdo_, je mets au jour], [_edĭdi_], [_editum_], [_edĕre_],
  [_elicio_, je fais sortir], [_elicui_], [_elicitum_], [_elicĕre_],
  [_eligo_, je choisis], [_elēgi_], [_electum_], [_eligĕre_],
  // TODO-OCR p-141: note (3), nom du verbe composé de _emo_ qui garde l’e (lu « coemo » ; image floue).
  [_ĕmo_, j’achète], [_ēmi_], [_emptum_], [_emĕre_#footnote[Des composés de _emo_, le verbe _coemo_ est le seul qui garde l’_e_. Les autres changent régulièrement (§ 339, 3°) l’_e_ en _i_ au présent et aux temps qui en sont formés. Ex. : _redimo_, je rachète ; _adimo_, j’enlève.]],
  [_excello_, je surpasse], [_pas de parfait_], [_pas de supin_], [_excellĕre_],
  [_extollo_, je lève], [_extŭli_], [_ēlātum_], [_extollĕre_],
  [_fallo_, je trompe], [_fĕfelli_], [_pas de supin_], [_fallĕre_],
  [_figo_, je fixe], [_fixi_], [_fixum_], [_figĕre_],
  [_fingo_, je façonne], [_finxi_], [_fictum_], [_fingĕre_],
  [_flecto_, je fléchis], [_flexi_], [_flexum_], [_flectĕre_],
  [_fluo_, je coule], [_fluxi_], [_pas de supin_], [_fluĕre_],
  [_fodio_, je creuse], [_fŏdi_], [_fossum_], [_fodĕre_],
  [_frango_, je brise], [_frēgi_], [_fractum_], [_frangĕre_],
  [_fremo_, je frémis], [_fremui_], [_pas de supin_], [_fremĕre_],
  [_fugio_, je fuis], [_fūgi_], [_pas de supin_], [_fugĕre_],
  [_fundo_, je verse], [_fūdi_], [_fūsum_], [_fundĕre_],
  [_fūro_, je suis furieux], [_pas de parfait_], [_pas de supin_], [_furĕre_],
  [_gĕro_, je porte ou je fais], [_gessi_], [_gestum_], [_gerĕre_],
  [_gĕmo_, je gémis], [_gemui_], [_pas de supin_], [_gemĕre_],
  [_gigno_, j’engendre], [_gĕnŭi_], [_gĕnĭtum_], [_gignĕre_#footnote[Le passif de ce verbe est inusité au parfait et aux temps qui en sont formés.]],
  [_ignosco_, je pardonne], [_ignōvi_], [_ignōtum_], [_ignoscĕre_],
  [_impingo_, je lance], [_impēgi_], [_impactum_], [_impingĕre_],
  [_incendo_, j’embrase], [_incendi_], [_incensum_], [_incendĕre_],
  [_incido_, je tombe dans ou sur], [_incĭdi_], [_incāsum_], [_incidĕre_],
  [_incido_, j’entaille], [_incĭdi_], [_incīsum_], [_incidĕre_],
  [_incumbo_, je me couche sur], [_incŭbŭi_], [_incubĭtum_], [_incumbĕre_],
  [_insido_, je m’assieds sur], [_insēdi_], [_insessum_], [_insidĕre_],
  [_intellĕgo_, je comprends], [_intellexi_], [_intellectum_], [_intellegĕre_],
  [_invīso_, je vais voir], [_invīsi_], [_pas de supin_], [_invisĕre_],
  [_jacio_, je jette], [_jēci_], [_jactum_], [_jacĕre_],
  [_lambo_, je lèche], [_pas de parfait_], [_pas de supin_], [_lambĕre_],
  [_lĕgo_, je lis ou je recueille, je choisis], [_lēgi_], [_lectum_], [_legĕre_#footnote[Les composés sont les uns en _-lego_ (ex. : _perlego_, je lis jusqu’au bout), les autres en _-ligo_ (ex. : _colligo_, je rassemble). Le parfait est partout _-lēgi_, sauf dans _diligo_, _intellego_, _neglego_, qui font _dilexi_, _intellexi_, _neglexi_ (voy. ces verbes à leur rang alphabétique).]],
  [_lino_, j’enduis], [_lēvi_ ou _līvi_], [_lĭtum_], [_linĕre_#footnote[Ordinairement on emploie le composé _oblĭno_, parf. _oblēvi_, supin _oblĭtum_.]],
  table.cell(colspan: 4)[_linquo_, je laisse, _inusité_ (voyez : _relinquo_).],
  [_mando_, je mâche], [_mandi_ (rare)], [_mansum_], [_mandĕre_],
  [_mergo_, je plonge], [_mersi_], [_mersum_], [_mergĕre_],
  [_mitto_, j’envoie], [_misi_], [_missum_], [_mittĕre_],
  [_necto_, je tresse], [_pas de parfait_], [_nexum_], [_nectĕre_#footnote[On trouve un parfait _nexui_ dans les composés.]],
  [_neglĕgo_, je néglige], [_neglexi_], [_neglectum_], [_neglegĕre_],
  [_nosco_, je connais], [_nōvi_], [_pas de supin_], [_noscĕre_],
  [_obsolesco_, je vieillis], [_obsolēvi_], [_pas de supin_], [_obsolescĕre_],
  [_occido_, je péris], [_occĭdi_], [_occāsum_], [_occidĕre_],
  [_occido_, je tue], [_occĭdi_], [_occīsum_], [_occidĕre_],
  [_offendo_, je choque], [_offendi_], [_offensum_], [_offendĕre_],
  [_pando_, je déploie], [_pandi_], [_passum_], [_pandĕre_],
  [_pango_, j’enfonce, je fiche], [_pas de parfait_], [_pas de supin_], [_pangĕre_],
  [_parco_, j’épargne], [_pĕperci_], [_parsum_], [_parcĕre_],
  [_pario_, j’enfante], [_pĕpĕri_], [_partum_], [_parĕre_],
  table.cell(colspan: 4)[mais _pariturus_ au participe futur],
  [_pasco_, je fais paître], [_pāvi_], [_pastum_], [_pascĕre_],
  [_pello_, je chasse], [_pĕpŭli_], [_pulsum_], [_pellĕre_#footnote[Les composés perdent le redoublement du parfait, suivant la règle (§ 217, 1°). _Repello_ (voy. ce verbe) est irrégulier.]],
  [_pendo_, je pèse], [_pĕpendi_], [_pensum_], [_pendĕre_],
  [_percello_, je frappe], [_percŭli_], [_perculsum_], [_percellĕre_],
  [_percutio_, je frappe], [_percussi_], [_percussum_], [_percutĕre_],
  [_perdo_, je perds], [_perdĭdi_], [_perdĭtum_], [_perdĕre_#footnote[Au passif, _perdo_ ne s’emploie qu’au participe _perditus_ et aux temps qui en sont formés. On trouve aussi _perdendus_. Autrement le passif de _perdo_ se remplace par _pereo_ (§ 276, Rem. III).]],
  [_pergo_, je poursuis ma route (pour _perrigo_, composé de _rego_)], [_perrexi_], [_perrectum_], [_pergĕre_],
  [_pingo_, je peins], [_pinxi_], [_pictum_], [_pingĕre_],
  [_pōno_, je place], [_pŏsŭi_], [_pŏsĭtum_], [_pōnĕre_],
  [_posco_, je réclame], [_pŏposci_], [_pas de supin_], [_poscĕre_#footnote[Contrairement à la règle donnée § 217, 1°, les composés de _posco_ gardent le redoublement au parfait : _deposco_, _depoposci_ ; _exposco_, _expoposci_.]],
  [_prehendo_ (ou _prendo_), je saisis], [_prehendi_ (ou _prendi_)], [_prehensum_ (ou _prensum_)], [_prehendĕre_ (ou _prendĕre_)],
  [_premo_, je presse], [_pressi_], [_pressum_], [_premĕre_],
  [_prodo_, je livre], [_prodĭdi_], [_proditum_], [_prodĕre_],
  [_pungo_, je pique], [_pŭpugi_], [_punctum_], [_pungĕre_#footnote[Des composés, la plupart n’ont pas de parfait. _Expungo_, j’efface, fait _expunxi_.]],
  [_quatio_, je secoue], [_pas de parfait_], [_quassum_], [_quatĕre_#footnote[Ce verbe s’emploie rarement. Voy. les composés _concutio_, _percutio_.]],
  [_quiesco_, je me repose], [_quiēvi_], [_quiētum_], [_quiescĕre_],
  [_recido_, je retombe], [_reccĭdi_ (mieux que _recidi_)], [_recāsum_], [_recidĕre_],
)

#table(
  columns: 4,
  table.header([*Indicatif présent*], [*Parfait*], [*Supin*], [*Infinitif*]),
  [_recido_, je retranche], [_recĭdi_], [_recīsum_], [_recidĕre_],
  [_reddo_, je rends], [_reddĭdi_], [_redditum_], [_reddĕre_],
  [_relinquo_, je laisse], [_relīqui_], [_relictum_], [_relinquĕre_],
  [_repello_, je repousse], [_reppŭli_ (mieux que _repuli_)], [_repulsum_], [_repellĕre_],
  [_rescindo_, j’arrache], [_rescīdi_], [_rescissum_], [_rescindĕre_],
  [_retundo_, je rabats], [_rettŭdi_ (mieux que _retudi_)], [_retūsum_], [_retundĕre_],
  [_rumpo_, je romps], [_rūpi_], [_ruptum_], [_rumpĕre_],
  [_ruo_, je me précipite], [_rui_], [_pas de supin_], [_ruĕre_#footnote[Plusieurs composés ont un supin en _-ūtum_. Ex. : _diruo_, je démolis ; supin _dirūtum_ ; _obruo_, j’écrase ; supin _obrūtum_.]],
  [_scando_, je gravis], [_scandi_], [_pas de supin_], [_scandĕre_#footnote[Le supin existe dans les composés. Ex. : _descendo_, je descends, parf. _descendi_, supin _descensum_.]],
  [_scindo_, je déchire], [_scīdi_], [_scissum_], [_scindĕre_],
  [_sero_, je sème], [_sēvi_], [_sātum_], [_serĕre_],
  [_sero_, j’attache], [_pas de parfait_], [_sertum_], [_serĕre_#footnote[Le parfait est aussi _erui_ dans les composés. Ex. : _insero_, j’insère ; parf. _erui_.]],
  table.cell(colspan: 4)[_sido_, je m’assieds (n’est guère usité que dans les composés).],
  [_sino_, je laisse], [_sīvi_], [_situm_], [_sinĕre_],
  [_sisto_, j’établis et je m’arrête], [_stiti_], [_stātum_], [_sistĕre_#footnote[Les composés n’ont pas de supin.]],
  [_spargo_, j’éparpille], [_sparsi_], [_sparsum_], [_spargĕre_],
  table.cell(colspan: 4)[_(specio)_ je vois, _inusité_. Voy. _aspicio_.],
  [_sperno_, je dédaigne], [_sprēvi_], [_sprētum_], [_spernĕre_],
  [_sterno_, j’abats], [_strāvi_], [_strātum_], [_sternĕre_],
  [_strepo_, je fais du bruit], [_strepui_], [_pas de supin_], [_strepĕre_],
  [_stringo_, je serre, j’étreins], [_strinxi_], [_strictum_], [_stringĕre_],
  [_struo_, je bâtis], [_struxi_], [_structum_], [_struĕre_],
  table.cell(colspan: 4)[_suesco_, je m’habitue, _peu usité_ (voy. _assuesco_ et _consuesco_).],
  [_surgo_, je me dresse (pour _surrigo_, composé de _rego_)], [_surrexi_], [_surrectum_], [_surgĕre_],
  [_tango_, je touche], [_tĕtĭgi_], [_tactum_], [_tangĕre_],
  table.cell(colspan: 4)[_temno_, je méprise, _inusité_ (voy. _contemno_).],
  [_tendo_, je tends], [_tětendi_], [_tentum_ (mieux que _tensum_)], [_tendĕre_],
  [_tollo_, j’élève], [_sustŭli_], [_sublātum_], [_tollĕre_],
  [_trādo_, je livre], [_tradĭdi_], [_traditum_], [_tradĕre_],
  [_trēmo_, je tremble], [_tremui_], [_pas de supin_], [_tremĕre_],
  [_tundo_, je frappe], table.cell(colspan: 3)[_à peu près inusité au parfait et au supin_#footnote[Voy. les composés _contundo_, _rētundo_.]],
  [_ūro_, je brûle], [_ussi_], [_ustum_], [_urĕre_],
  [_vello_, j’arrache], [_velli_], [_vulsum_], [_vellĕre_],
  [_vendo_, je vends], [_vendĭdi_], [_venditum_], [_vendĕre_#footnote[Au passif, le verbe _vendo_ ne s’emploie qu’au participe _venditus_ et aux temps qui en sont formés ; on trouve aussi _vendendus_. Autrement le passif de _vendo_ se remplace par _veneo_ (§ 276, Rem. III).]],
  [_verto_, je tourne], [_verti_], [_versum_], [_vertĕre_],
  [_vinco_, je vaincs], [_vīci_], [_victum_], [_vincĕre_],
  table.cell(colspan: 4)[_viso_, je vais voir, _peu usité_ (voy. _inviso_).],
  [_vivo_, je vis], [_vixi_], [_victum_], [_vivĕre_],
  [_vŏmo_, je vomis], [_vomui_], [_vomitum_], [_vomĕre_],
)

== Quatrième conjugaison

#sect(229)

#table(
  columns: (auto, auto, auto, auto),
  align: left,
  table.header(strong[Indicatif présent], strong[Parfait], strong[Supin], strong[Infinitif]),
  [_ăpério_, j'ouvre], [_aperui_], [_apertum_], [_aperīre_],
  [_compério_, j'apprends], [_comperi_], [_compertum_], [_comperīre_],
  [_farcio_, je bourre, je remplis de], [_farsi_], [_fartum_], [_farcīre_],
  [_fulcio_, j'étaye], [_fulsi_], [_fultum_], [_fulcīre_],
  [_haurio_, je puise], [_hausi_], [_haustum_], [_haurīre_],
  [_ŏpério_, je couvre], [_operui_], [_opertum_], [_operīre_],
  [_rĕpério_, je trouve], [_repperi_ (mieux que _reperi_)], [_repertum_], [_reperīre_],
  [_sæpio_, j'enclos], [_sæpsi_], [_sæptum_], [_sæpīre_],
  [_sălio_, je saute], [_salui_], [_pas de supin_], [_salīre_],
  [_sancio_, je consacre], [_sanxi_], [_sanctum_], [_sancīre_],
  [_sentio_, je sens, je pense], [_sensi_], [_sensum_], [_sentīre_],
  [_sepelio_, j'ensevelis], [_sepelivi_], [_sepultum_], [_sepelīre_],
  [_venio_, je viens], [_veni_], [_ventum_], [_venīre_],
  [_vincio_, j'enchaîne], [_vinxi_], [_vinctum_], [_vincīre_],
)

#remarque[Plusieurs verbes de la quatrième conjugaison n'ont ni parfait ni supin.

- Ex. : _Ferīre_, frapper ; _superbīre_, être orgueilleux ; etc.]

== Observations sur diverses formes verbales

#sect(230) On a vu, par le tableau de la première conjugaison, que, dans les parfaits réguliers de l'indicatif, du subjonctif et de l'infinitif, ainsi qu'au plus-que-parfait, au futur antérieur de l'indicatif et au plus-que-parfait du subjonctif, on _peut_ supprimer :

1° _vi_ devant _s_.

- Ex. : _amasti_, pour _amavisti_ ; _amasse_, pour _amavisse_, etc.

2° _ve_ devant _r_#footnote[Il faut excepter la forme _amavere_, qui ne devient jamais _amare_.].

- Ex. : _amarim_, pour _amaverim_ ; _amaram_, pour _amaveram_, etc.

Les mêmes suppressions peuvent se faire également au parfait des verbes suivants :

1° _deleo_, je détruis.

- Ex. : _delērunt_, pour _deleverunt_ ; _delesti_, pour _delevisti_, etc.

2° _fleo_, je pleure.

- Ex. : _flesse_, pour _flevisse_ ; _fleras_, pour _fleveras_, etc.

3° _impleo_, je remplis.

- Ex. : _implērat_, pour _impleverat_ ; _implessem_, pour _implevissem_, etc.

De même : _compleo_, j'emplis.

- Ex. : _complēris_, p. _compleveris_ ; _complesset_, p. _complevisset_, etc.

4° _moveo_ ou _commoveo_, je remue.

- Ex. : _commōrat_, p. _commoverat_ ; _commossem_, p. _commovissem_, etc.

5° _nosco_ ou _cognosco_, je connais.

- Ex. : _nōrunt_, pour _noverunt_ ; _nosti_, pour _novisti_, etc.

6° _consuesco_, je m'habitue.

- Ex. : _consuērit_, pour _consueverit_ ; _consuesse_, pour _consuevisse_, etc.

#sect(231) Dans les parfaits en _-ivi_ on peut supprimer, comme on le voit par la conjugaison de _audio_ : 1° _vi_ devant _s_ ; 2° _v_ devant _er_.

- Ex. : _audisti_, pour _audivisti_ ; _audierunt_, pour _audiverunt_.

#remarque[I°. Il est rare qu'on supprime _v_ devant _i_. Ainsi l'on ne dit pas bien _audiit_ pour _audivit_. Toutefois, au parfait du verbe _peto_ (voy. § 227), on trouve _petii_ et _petiit_ aussi bien que _petivi_ et _petivit_.

Voyez aussi la conjugaison du verbe _eo_ (§ 276).

II°. Le parfait de _desino_ ne prend nulle part le _v_. Ainsi l'on dit _desisti_ (et non _desivisti_), _desierunt_ (et non _desiverunt_), _desieram_ (et non _desiveram_). Les formes _desii_, _desiit_, _desiimus_ se remplacent par _destiti_, _destitit_, _destitimus_ (du verbe _desisto_, synonyme de _desino_).]

#sect(232) Les trois verbes _dico_, je dis, _duco_, je guide, _facio_, je fais, font à la 2e pers. sing. de l'impératif présent _dic_, _duc_, _fac_.

Les verbes composés de _facio_ qui font _-ficio_ (§ 277, Rem. I) ont l'impératif régulier.

- Ex. : _conficio_, j'achève ; impérat. _confice_ ; _efficio_, j'effectue ; impérat. _effice_.

Les composés qui font _-facio_ (_calefacio_, etc.) ne se rencontrent pas à la 2e pers. sing. de l'impératif présent, non plus que les composés de _dico_.

Les composés de _duco_ font la 2e pers. sing. de l'impératif présent en _duc_.

- Ex. : _educ_, de _edūco_, je fais sortir.

== Observations sur l'emploi des temps et des modes de la conjugaison latine

#sect(233) *Le parfait ou passé.* — À l'indicatif, le _parfait_ (ou _passé_) latin correspond à la fois à notre passé _défini_, à notre passé _indéfini_ et à notre passé _antérieur_.

Ainsi _j'aimai_, _j'ai aimé_, _j'eus aimé_ se rendront également par _amavi_.

#sect(234) *Impératifs.* — Le latin a _deux_ impératifs.

L'impératif _présent_ sert à exprimer un ordre qui doit être exécuté _sur-le-champ_.

L'impératif _futur_ sert à exprimer un ordre qui doit être exécuté seulement _après un certain intervalle de temps_.

- Ex. : Demande demain, on te donnera ; pour le moment va-t'en, _cras petito, dabitur ; nunc abi._ (Plaute, _Mercator_, IV, 4, 30.)

#remarque[I°. On voit, par le tableau des conjugaisons, que les formes de l'impératif présent (_es_, sois ; _este_, soyez ; _ama_, aime ; _amate_, aimez ; etc.) peuvent s'employer également comme formes d'impératif futur. Mais les impératifs en _-to_ et en _-tote_ (_esto_, _estote_, _amato_, _amatote_) ne sont que des impératifs futurs et ne s'emploient pas comme impératifs présents (1)#footnote[Cette règle souffre une exception : dans le verbe _scio_, « je sais », la forme de l'impératif présent n'est pas employée ; on dit toujours _scito_, _scitote_.].

L'impératif en _-to_ s'emploie surtout dans les textes de lois.

II°. Dans les textes de lois, on rencontre aussi une troisième personne de l'impératif, qui se forme en ajoutant _-o_ à la troisième personne de l'indicatif présent.

- Ex. : _amat_, impératif _amato_ ; _amant_, impératif _amanto_.]

Ces troisièmes personnes de l'impératif sont à peu près inusitées dans le langage ordinaire, à l'exception de _esto_ (3e pers. du singulier de l'impératif du verbe _sum_), qui s'emploie dans le sens de « soit », « eh bien ! soit ».

#sect(235) *Moyen de rendre le conditionnel.* — Le latin n'a pas de conditionnel.

Le conditionnel _passé_ du français se rend en latin par le _plus-que-parfait_ du subjonctif.

- Ex. : Si je ne connaissais pas ton caractère, je me serais enfui effrayé comme les autres, _nisi nossem tuum animum, simili fugissem metu._ (Phèdre, _Fables_, I, 11, 15.)

Quant au conditionnel _simple_, il se rend en latin par l'_imparfait_ du subjonctif, s'il a le sens d'un conditionnel _présent_, c'est-à-dire si le sens permet d'y ajouter : _en ce moment_, _actuellement_, etc.

- Ex. : Si tu avais de la voix, aucun oiseau ne l'emporterait sur toi (entendez : actuellement, au moment où je parle), _si vocem haberes, nulla prior ales_#footnote[_Ales_, gén. _alitis_, mot poétique pour _avis_.] _foret._ (Phèdre, _Fables_, I, 13, 8.)

Le conditionnel simple se rend au contraire en latin par le _présent_ du subjonctif, s'il a le sens d'un conditionnel _futur_, c'est-à-dire si le sens permet d'y ajouter : _un jour_, _dans l'avenir_, etc.

- Ex. : S'il venait une fois à s'échapper, Jupiter lui-même ne pourrait le rattraper (non pas : _maintenant_, mais : le jour où cela arriverait), _elapsum semel non ipse possit Juppiter reprehendere._ (Phèdre, _Fables_, V, 8, 4.)

#remarque[I°. On remarquera le sens particulier de certaines expressions, qui ne peuvent pas bien se ramener à la règle précédente.

- _Velim_, je voudrais (si ce qu'on désire est encore possible).
- _Vellem_, je voudrais ou j'aurais voulu (si ce qu'on aurait désiré n'est plus possible).
- _Credas_, vous croiriez ; _dicas_, vous diriez.
- _Crederes_, vous auriez cru ; _diceres_, vous auriez dit.
- _Quis credat ?_ Qui croirait ?
- _Quis crederet ?_ Qui aurait cru ?

II°. A la première personne du singulier, le subjonctif présent, employé dans le sens du conditionnel français, se remplace en général par le subjonctif parfait.

- Ex. : _Dixerim_ (plutôt que _dicam_), je dirais volontiers (Phèdre, _Fables_, I, 14, 17.)

III°. Le français emploie le conditionnel présent ou le conditionnel passé des verbes ou des expressions marquant une idée de possibilité ou d'obligation. Mais en latin on se sert de l'indicatif (présent, imparfait, passé ou plus-que-parfait), quand le sens est que telle ou telle chose ne se fait pas, ne s'est pas faite, ne se fera pas, mais que l'on peut ou doit, que l'on a pu ou dû la faire réellement.

- Je pourrais, je devrais parler (entendez : mais je n'ai pas l'intention de parler) : _possum_ ou _debeo dicere_.
- J'aurais pu, j'aurais dû parler (entendez : mais je ne parle pas) : _poteram_ ou _debebam dicere_.
- J'aurais pu, j'aurais dû parler (entendez : mais je n'ai point parlé) : _potui_ ou _debui dicere_.
- J'aurais pu, j'aurais dû (antérieurement à tel moment du passé) faire telle ou telle chose (entendez : mais je ne l'avais pas faite au moment dont il s'agit) : _potueram_ ou _debueram aliquid facere_.

On trouve ainsi employées par analogie avec _possum_ les expressions _licet_, _facile est_, _difficile (longum magnum) est_, etc., et par analogie avec _debeo_, les expressions _oportet_, _decet_, _æquum est_, _consentaneum est_, _melius est_, etc., et le verbe _esse_ accompagné d'un adjectif verbal en _-dus_.

- Ex. : J'aurais dû tomber sur le champ de bataille (entendez : mais je ne suis pas tombé), _mihi in acie cadendum fuit._]

#sect(236) *Gérondif.* — On se rendra compte du sens du _gérondif_ en comparant les phrases suivantes avec leur traduction latine :

#table(
  columns: (auto, 1fr, auto),
  stroke: none,
  inset: (x: 6pt, y: 4pt),
  [_Accus._], [Né pour agir,], [_natus ad agendum._],
  [_Gén._], [Désireux de voir,], [_cupidus videndi._],
  [], [Le désir de voir,], [_cupiditas videndi._],
  [_Dat._], [Propre à agir,], [_aptus agendo._],
  [_Abl._], [En lisant (m. à m. : par le fait de lire) il est devenu savant,], [_legendo doctus evasit._],
  [], [Il place son plaisir dans l'étude (m. à m. : dans le fait d'étudier),], [_voluptatem ponit in discendo._],
)

#remarque[I°. En latin, les prépositions ne se construisent jamais avec l'infinitif ; celles qui gouvernent l'accusatif ne peuvent se construire qu'avec l'accusatif du _gérondif_, celles qui gouvernent l'ablatif ne peuvent se construire qu'avec l'ablatif du _gérondif_.

II°. L'_accusatif_ du gérondif ne s'emploie jamais qu'après une préposition (ordinairement _ad_).

L'_ablatif_ du gérondif s'emploie tantôt seul, tantôt après une préposition (_in_, _de_, _ex_, _ab_).

III°. Il y a des cas où l'infinitif français précédé d'une préposition ne se rend pas par le gérondif. (Voy. § 456, Remarque I.)]

#sect(237) *_Venio lusum._* — L'infinitif français se rend par le _supin_ en _-um_ après les verbes qui marquent un _mouvement_ (aller, venir, courir, envoyer, etc.).

- Ex. : Je viens jouer (c'est-à-dire : pour jouer), _venio lusum._
- Il est venu raconter cette affaire, _venit narratum eam rem._

#remarque[On dit toutefois plus habituellement : _ludendi gratia_, _ejus rei narrandæ causa_ (§ 314, Rem.).]

#sect(238) *_Res jucunda auditu._* — Après certains adjectifs (agréable, beau, facile, etc.), l'infinitif français précédé de _à_ se rend par le _supin_ en _-u_.

- Ex. : Chose agréable à entendre, _res jucunda auditu._
- Facile à aimer, _facilis amatu._

#remarque[Le supin en _-u_ ne se rencontre que pour un très petit nombre de verbes. On le remplace habituellement par _ad_ avec le gérondif en _-dum_.

- Ex. : Chose agréable à entendre, _res jucunda ad audiendum_ (m. à m. : agréable pour ce qui est d'entendre)#footnote[L'emploi de _ad_ dans des constructions de ce genre est dérivé de locutions comme celle-ci : _situs ad aspectum præclarus_, lit. : situation belle pour ce qui est de la vue.].
- Facile à aimer, _facilis ad amandum._]

#sect(239) *_Erat facturus ludos quidam nobilis._* — Le _participe futur_ s'emploie ordinairement joint au verbe _sum_.

Il peut exprimer trois idées différentes :

1° Il peut marquer que quelqu'un est destiné à faire l'action exprimée par le verbe.

- Ex. : Scipion est destiné à terminer cette guerre, _Scipio hoc bellum confecturus est._

De même : Scipion était destiné à terminer cette guerre, _Scipio hoc bellum confecturus erat_ ; et ainsi de suite.

2° Il peut marquer que quelqu'un a l'_intention_ de faire l'action exprimée par le verbe.

- Ex. : J'ai l'intention de lire ce livre, _hunc librum lecturus sum._
- J'avais l'intention de lire ce livre, _hunc librum lecturus eram._
- Un certain noble avait l'intention de célébrer des jeux, _erat facturus ludos quidam nobilis._ (Phèdre, _Fables_, V, 7, 16.)#footnote[Voyez dans César (_B. G._, I, 5, 3 ; III, 9, 6), et dans Cornélius Nepos (_Hann._, 10, 4 et 5).]

3° Il peut marquer que quelqu'un est sur le point de faire l'action exprimée par le verbe.

- Ex. : Les abeilles vont sortir (de leur ruche), _apes evolaturæ sunt_ ; elles allaient sortir, etc., _evolaturæ erant_.#footnote[Voy. dans César, _B. G._, I, 3, 6.]

4° Enfin précédé de la conjonction _si_, il correspond au verbe français _vouloir_ employé comme dans l'exemple suivant :

- Ex. : Il faut m'aimer pour moi-même, si vous voulez que nous soyons de vrais amis, _me ipsum ames oportet, si veri amici futuri sumus._ (Cic., _de Fin._, II, 26, 85.)

#remarque[Certains auteurs, contrairement au bon usage, emploient aussi le participe futur _tout seul_, en lui donnant le sens de : _sur le point de_, ou de : _dans l'intention de_.

- Ex. : Hamilcar, sur le point de faire passer son armée en Afrique, offrit un sacrifice aux dieux, _Hamilcar, in Africam exercitum trajecturus, sacrificavit._
- Les Gaulois vinrent aux environs de Clusium, dans l'intention d'attaquer la légion romaine et son camp, _Galli ad Clusium venerunt, legionem Romanam castraque oppugnaturi._

Toutefois on trouve, dès l'époque classique, _futurus_ et _venturus_, employés sans le verbe _sum_ et avec le sens d'adjectifs qualificatifs.

- Ex. : L'idée d'un bien futur (à venir), _opinio venturi boni_ (Cic., _Tuscul._, IV, 7, 14).]

#sect(240) *Infinitif futur actif sans _esse_.* — On sous-entend très souvent l'infinitif _esse_ au futur de l'infinitif actif.

- Ex. : _Juravit se illum statim interfecturum_ (sous-ent. _esse_), il jura qu'il le tuerait sur-le-champ.

(Voy. un autre exemple, Phèdre, _Fables_, V, 7, 22.)

== Première conjugaison

#sect(241)

#paradigme(("Présent", "Je suis aimé (on m'aime)", "Que je sois aimé (qu'on m'aime)"),
  ("S. 1", "ămŏr", "ămer"),
  ("S. 2", "amāris", "amēris ou amēre"),
  ("S. 3", "amātur", "amētur"),
  ("P. 1", "amāmur", "amēmur"),
  ("P. 2", "amāmini", "amēmini"),
  ("P. 3", "amantur", "amentur"),
)

#paradigme(("Imparfait", "J'étais aimé (on m'aimait)", "Que je fusse aimé (qu'on m'aimât)"),
  ("S. 1", "ămābar", "amārer"),
  ("S. 2", "amābāris ou amābāre", "amārēris ou amārēre"),
  ("S. 3", "amābātur", "amārētur"),
  ("P. 1", "amābāmur", "amārēmur"),
  ("P. 2", "amābāmini", "amārēmini"),
  ("P. 3", "amābantur", "amārentur"),
)

#paradigme(("Futur", "Je serai aimé (on m'aimera)", ""),
  ("S. 1", "amābor", ""),
  ("S. 2", "amābēris ou amābere", ""),
  ("S. 3", "amābitur", ""),
  ("P. 1", "amābimur", ""),
  ("P. 2", "amābimini", ""),
  ("P. 3", "amābuntur", ""),
)

#paradigme(("Parfait ou passé", "Je fus aimé, etc. (on m'aima, etc.)", "Que j'aie été aimé (qu'on m'ait aimé)"),
  ("S. 1", "amātus (-a, -um) sum", "amātus (-a, -um) sim"),
  ("S. 2", "— es", "— sis"),
  ("S. 3", "— est", "— sit"),
  ("P. 1", "amāti (-ae, -a) sumus", "amāti (-ae, -a) simus"),
  ("P. 2", "— estis", "— sitis"),
  ("P. 3", "— sunt", "— sint"),
)

#paradigme(("Plus-que-parfait", "J'avais été aimé (on m'avait aimé)", "Que j'eusse été aimé (qu'on m'eût aimé)"),
  ("S. 1", "amātus (-a, -um) eram", "amātus (-a, -um) essem"),
  ("S. 2", "— erās", "— essēs"),
  ("S. 3", "— erat", "— esset"),
  ("P. 1", "amāti (-ae, -a) erāmus", "amāti (-ae, -a) essēmus"),
  ("P. 2", "— erātis", "— essētis"),
  ("P. 3", "— erant", "— essent"),
)

#paradigme(("Futur antérieur", "J'aurai été aimé (on m'aura aimé)", ""),
  ("S. 1", "amātus (-a, -um) erō", ""),
  ("S. 2", "— eris", ""),
  ("S. 3", "— erit", ""),
  ("P. 1", "amāti (-ae, -a) erimus", ""),
  ("P. 2", "— eritis", ""),
  ("P. 3", "— erunt", ""),
)

=== Verbe _amŏr_, je suis aimé (on m'aime).

#table(
  columns: (1fr, 1fr, 1fr),
  align: left,
  table.header(strong[Impératif], strong[Infinitif], strong[Participe]),
  [Sois aimé (maintenant) \ S. 2 _amāre_ \ P. 2 _amāmini_ \ Sois aimé (plus tard) \ S. 2 _amāre_ \ P. 2 _amāmini_],
  [Être aimé \ _amāri_ \ Devoir être aimé \ _amātum_ (invariable) _īri_ \ Avoir été aimé \ _amātum (-am, -um)_ _esse_],
  [Aimé, ayant été aimé \ _amātus (-a, -um)_],
)

=== Adjectif verbal

_Amandus (-a, -um)_, qui doit être aimé (qu'on doit aimer).

On conjugue sur _amŏr_ les verbes suivants :

_Accūsŏr_, je suis accusé (on m'accuse) ; — _dēlectŏr_, je suis charmé (on me charme) ; — _jūdicŏr_, je suis jugé (on me juge) ; — _laudŏr_, je suis loué (on me loue) ; — _servŏr_, je suis conservé (on me conserve) ; — _vītŏr_, je suis évité (on m'évite) ; — _vōcŏr_, je suis appelé (on m'appelle).

=== Verbe _ămŏr_, je suis aimé (on m’aime)

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [], [Sois aimé (maintenant)], [Être aimé], [],
  [S.], [2 (_ămārĕ_)], [_ămārī_], [],
  [P.], [2 (_amāmĭnĭ_)], [], [],
  [], [Sois aimé (plus tard)], [Devoir être aimé], [],
  [S.], [2 (_ămārĕ_)], [_ămātum_ (invariable) _īrī_], [],
  [P.], [2 (_amāmĭnĭ_)], [], [],
  [], [], [Avoir été aimé], [Aimé, ayant été aimé],
  [], [], [_ămātum_ (-am, -um) _essĕ_], [_ămātŭs_ (-ă, -um)],
)

==== Adjectif verbal

_Amandŭs_ (-ă, -um), qui doit être aimé (qu’on doit aimer).

On conjugue sur _ămŏr_ les verbes suivants :

- _Accūsŏr_, je suis accusé (on m’accuse) ;
- _dēlectŏr_, je suis charmé (on me charme) ;
- _jūdicŏr_, je suis jugé (on me juge) ;
- _laudŏr_, je suis loué (on me loue) ;
- _servŏr_, je suis conservé (on me conserve) ;
- _vitŏr_, je suis évité (on m’évite) ;
- _vŏcŏr_, je suis appelé (on m’appelle).

=== #sect(242) DEUXIÈME CONJUGAISON. — VERBE

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  table.cell(colspan: 3)[*Présent*],
  [], [Je suis détruit (on me détruit)], [Que je sois détruit (qu’on me détruise)],
  [S. 1], [_dēlĕŏr_], [_dēlĕar_],
  [S. 2], [_dēlērĭs_], [_dēlĕārĭs_ ou _dēlĕārĕ_],
  [S. 3], [_dēlētŭr_], [_dēlĕātŭr_],
  [P. 1], [_dēlēmŭr_], [_dēlĕāmŭr_],
  [P. 2], [_dēlēmĭnĭ_], [_dēlĕāmĭnĭ_],
  [P. 3], [_dēlentŭr_], [_dēlĕantŭr_],
  table.cell(colspan: 3)[*Imparfait*],
  [], [J’étais détruit (on me détruisait)], [Que je fusse détruit (qu’on me détruisît)],
  [S. 1], [_dēlēbăr_], [_dēlĕrĕr_],
  [S. 2], [_dēlēbārĭs_ ou _dēlēbārĕ_], [_dēlĕrērĭs_ ou _dēlĕrērĕ_],
  [S. 3], [_dēlēbātŭr_], [_dēlĕrētŭr_],
  [P. 1], [_dēlēbāmŭr_], [_dēlĕrēmŭr_],
  [P. 2], [_dēlēbāmĭnĭ_], [_dēlĕrēmĭnĭ_],
  [P. 3], [_dēlēbantŭr_], [_dēlĕrentŭr_],
  table.cell(colspan: 3)[*Futur*],
  [], [Je serai détruit (on me détruira)], [],
  [S. 1], [_dēlēbŏr_], [],
  [S. 2], [_dēlēbĕrĭs_ ou _dēlēbĕrĕ_], [],
  [S. 3], [_dēlēbĭtŭr_], [],
  [P. 1], [_dēlēbĭmŭr_], [],
  [P. 2], [_dēlēbĭmĭnĭ_], [],
  [P. 3], [_dēlēbuntŭr_], [],
  table.cell(colspan: 3)[*Parfait ou passé*],
  [], [Je fus détruit (on me détruisit), etc.], [Que j’aie été détruit (qu’on m’ait détruit)],
  [S. 1], [_dēlētŭs_ (-ă, -um) _sum_], [_dēlētŭs_ (-ă, -um) _sim_],
  [S. 2], [— _ĕs_], [— _sīs_],
  [S. 3], [— _est_], [— _sit_],
  [P. 1], [_dēlētī_ (-æ, -ă) _sŭmŭs_], [_dēlētī_ (-æ, -ă) _sīmŭs_],
  [P. 2], [— _estĭs_], [— _sītĭs_],
  [P. 3], [— _sunt_], [— _sint_],
  table.cell(colspan: 3)[*Plus-que-parfait*],
  [], [J’avais été détruit (on m’avait détruit)], [Que j’eusse été détruit (qu’on m’eût détruit)],
  [S. 1], [_dēlētŭs_ (-ă, -um) _ĕram_], [_dēlētŭs_ (-ă, -um) _essĕm_],
  [S. 2], [— _ĕrās_], [— _essēs_],
  [S. 3], [— _ĕrăt_], [— _essĕt_],
  [P. 1], [_dēlētī_ (-æ, -ă) _ĕrāmŭs_], [_dēlētī_ (-æ, -ă) _essēmŭs_],
  [P. 2], [— _ĕrātĭs_], [— _essētĭs_],
  [P. 3], [— _ĕrant_], [— _essent_],
  table.cell(colspan: 3)[*Futur antérieur*],
  [], [J’aurai été détruit (on m’aura détruit)], [],
  [S. 1], [_dēlētŭs_ (-ă, -um) _ĕrō_], [],
  [S. 2], [— _ĕrĭs_], [],
  [S. 3], [— _ĕrĭt_], [],
  [P. 1], [_dēlētī_ (-æ, -ă) _ĕrĭmŭs_], [],
  [P. 2], [— _ĕrĭtĭs_], [],
  [P. 3], [— _ĕrunt_], [],
)

==== Verbe _dēlĕŏr_, je suis détruit (on me détruit)

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [], [Sois détruit (maintenant)], [Être détruit], [],
  [S.], [2 (_dēlērĕ_)], [_dēlērī_], [],
  [P.], [2 (_dēlēmĭnī_)], [], [],
  [], [Sois détruit (plus tard)], [Devoir être détruit], [],
  [S.], [2 (_dēlērĕ_)], [_dēlētum_ (invariable) _īrī_], [],
  [P.], [2 (_dēlēmĭnī_)], [], [],
  [], [], [Avoir été détruit], [Détruit, ayant été détruit],
  [], [], [_dēlētum_ (-am, -um) _essĕ_], [_dēlētŭs_ (-ă, -um)],
)

==== Adjectif verbal

_Dēlendŭs_ (-ă, -um), qui doit être détruit (qu’on doit détruire).

On conjugue sur _dēlĕŏr_ les verbes suivants :

1° _Dēflĕŏr_ (_dēflētus sum_), je suis pleuré (on me pleure) ; — _implēŏr_ (_implētus sum_), je suis rempli (on me remplit).

2° _Dŏcĕŏr_ (_doctus sum_), je suis instruit (on m’instruit) ; — _mŏnĕŏr_ (_mŏnĭtus sum_), je suis averti (on m’avertit) ; — _mŏvĕŏr_ (_mōtus sum_), je suis remué (on me remue).

=== #sect(243) TROISIÈME CONJUGAISON. — PREMIER TYPE

==== Verbe _lĕgŏr_, je suis lu (on me lit)

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  table.cell(colspan: 3)[*Présent*],
  [], [Je suis lu (on me lit)], [Que je sois lu (qu’on me lise)],
  [S. 1], [_lĕgŏr_], [_legăr_],
  [S. 2], [_legĕrĭs_], [_legārĭs_ ou _legārĕ_],
  [S. 3], [_legĭtŭr_], [_legātŭr_],
  [P. 1], [_legĭmŭr_], [_legāmŭr_],
  [P. 2], [_legĭmĭnĭ_], [_legāmĭnĭ_],
  [P. 3], [_leguntŭr_], [_legantŭr_],
  table.cell(colspan: 3)[*Imparfait*],
  [], [J’étais lu (on me lisait)], [Que je fusse lu (qu’on me lût)],
  [S. 1], [_legēbăr_], [_legĕrĕr_],
  [S. 2], [_legēbārĭs_ ou _legēbārĕ_], [_legĕrērĭs_ ou _legĕrērĕ_],
  [S. 3], [_legēbātŭr_], [_legĕrētŭr_],
  [P. 1], [_legēbāmŭr_], [_legĕrēmŭr_],
  [P. 2], [_legēbāmĭnĭ_], [_legĕrēmĭnĭ_],
  [P. 3], [_legēbantŭr_], [_legĕrentŭr_],
  table.cell(colspan: 3)[*Futur*],
  [], [Je serai lu (on me lira)], [],
  [S. 1], [_lĕgăr_], [],
  [S. 2], [_legērĭs_ ou _legērĕ_], [],
  [S. 3], [_legētŭr_], [],
  [P. 1], [_legēmŭr_], [],
  [P. 2], [_legēmĭnĭ_], [],
  [P. 3], [_legentŭr_], [],
  table.cell(colspan: 3)[*Parfait ou passé*],
  [], [Je fus lu (on me lut), etc.], [Que j’aie été lu (qu’on m’ait lu)],
  [S. 1], [_lectŭs_ (-ă, -um) _sum_], [_lectŭs_ (-ă, -um) _sim_],
  [S. 2], [— _ĕs_], [— _sīs_],
  [S. 3], [— _est_], [— _sit_],
  [P. 1], [_lectī_ (-æ, -ă) _sŭmŭs_], [_lectī_ (-æ, -ă) _sīmŭs_],
  [P. 2], [— _estĭs_], [— _sītĭs_],
  [P. 3], [— _sunt_], [— _sint_],
  table.cell(colspan: 3)[*Plus-que-parfait*],
  [], [J’avais été lu (on m’avait lu)], [Que j’eusse été lu (qu’on m’eût lu)],
  [S. 1], [_lectŭs_ (-ă, -um) _ĕram_], [_lectŭs_ (-ă, -um) _essĕm_],
  [S. 2], [— _ĕrās_], [— _essēs_],
  [S. 3], [— _ĕrăt_], [— _essĕt_],
  [P. 1], [_lectī_ (-æ, -ă) _ĕrāmŭs_], [_lectī_ (-æ, -ă) _essēmŭs_],
  [P. 2], [— _ĕrātĭs_], [— _essētĭs_],
  [P. 3], [— _ĕrant_], [— _essent_],
  table.cell(colspan: 3)[*Futur antérieur*],
  [], [J’aurai été lu (on m’aura lu)], [],
  [S. 1], [_lectŭs_ (-ă, -um) _ĕrō_], [],
  [S. 2], [— _ĕrĭs_], [],
  [S. 3], [— _ĕrĭt_], [],
  [P. 1], [_lectī_ (-æ, -ă) _ĕrĭmŭs_], [],
  [P. 2], [— _ĕrĭtĭs_], [],
  [P. 3], [— _ĕrunt_], [],
)

==== Impératif, infinitif, participe

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [], [Sois lu (maintenant)], [Être lu], [],
  [S.], [2 (_lĕgĕrĕ_)], [_lĕgī_], [],
  [P.], [2 (_legĭmĭnī_)], [], [],
  [], [Sois lu (plus tard)], [Devoir être lu], [],
  [S.], [2 (_lĕgĕrĕ_)], [_lectum_ (invariable) _īrī_], [],
  [P.], [2 (_legĭmĭnī_)], [], [],
  [], [], [Avoir été lu], [Lu, ayant été lu],
  [], [], [_lectum_ (-am, -um) _essĕ_], [_lectŭs_ (-ă, -um)],
)

==== Adjectif verbal

_Lĕgendŭs_ (-ă, -um), qui doit être lu (qu’on doit lire).

On conjugue sur _lĕgŏr_ les verbes suivants :

- _Emŏr_ (_emptus sum_), je suis acheté (on m’achète) ;
- _indŭŏr_ (_indūtus sum_), je suis revêtu (on me revêt) ;
- _dūcŏr_ (_ductus sum_), je suis conduit (on me conduit) ;
- _mittŏr_ (_missus sum_), je suis envoyé (on m’envoie) ;
- _prĕmŏr_ (_pressus sum_), je suis accablé (on m’accable), etc.

=== #sect(244) TROISIÈME CONJUGAISON. — SECOND TYPE

==== Verbe _căpiŏr_, je suis pris (on me prend)

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  table.cell(colspan: 3)[*Présent*],
  [], [Je suis pris (on me prend)], [Que je sois pris (qu’on me prenne)],
  [S. 1], [_cāpiŏr_], [_cāpiar_],
  [S. 2], [_cāpĕrĭs_], [_cāpiārĭs_ ou _cāpiārĕ_],
  [S. 3], [_cāpĭtŭr_], [_cāpiātŭr_],
  [P. 1], [_cāpĭmŭr_], [_cāpiāmŭr_],
  [P. 2], [_cāpĭmĭnĭ_], [_cāpiāmĭnĭ_],
  [P. 3], [_capiuntŭr_], [_capiantŭr_],
  table.cell(colspan: 3)[*Imparfait*],
  [], [J’étais pris (on me prenait)], [Que je fusse pris (qu’on me prît)],
  [S. 1], [_cāpiēbăr_], [_cāpĕrĕr_],
  [S. 2], [_cāpiēbārĭs_ ou _cāpiēbārĕ_], [_cāpĕrērĭs_ ou _cāpĕrērĕ_],
  [S. 3], [_cāpiēbātŭr_], [_cāpĕrētŭr_],
  [P. 1], [_cāpiēbāmŭr_], [_cāpĕrēmŭr_],
  [P. 2], [_cāpiēbāmĭnĭ_], [_cāpĕrēmĭnĭ_],
  [P. 3], [_cāpiēbantŭr_], [_cāpĕrentŭr_],
  table.cell(colspan: 3)[*Futur*],
  [], [Je serai pris (on me prendra)], [],
  [S. 1], [_cāpiăr_], [],
  [S. 2], [_cāpiērĭs_ ou _cāpiērĕ_], [],
  [S. 3], [_cāpiētŭr_], [],
  [P. 1], [_cāpiēmŭr_], [],
  [P. 2], [_cāpiēmĭnĭ_], [],
  [P. 3], [_cāpientŭr_], [],
  table.cell(colspan: 3)[*Parfait ou passé*],
  [], [Je fus pris (on me prit), etc.], [Que j’aie été pris (qu’on m’ait pris)],
  [S. 1], [_captŭs_ (-ă, -um) _sum_], [_captŭs_ (-ă, -um) _sim_],
  [S. 2], [— _ĕs_], [— _sīs_],
  [S. 3], [— _est_], [— _sit_],
  [P. 1], [_captī_ (-æ, -ă) _sŭmŭs_], [_captī_ (-æ, -ă) _sīmŭs_],
  [P. 2], [— _estĭs_], [— _sītĭs_],
  [P. 3], [— _sunt_], [— _sint_],
  table.cell(colspan: 3)[*Plus-que-parfait*],
  [], [J’avais été pris (on m’avait pris)], [Que j’eusse été pris (qu’on m’eût pris)],
  [S. 1], [_captŭs_ (-ă, -um) _ĕram_], [_captŭs_ (-ă, -um) _essĕm_],
  [S. 2], [— _ĕrās_], [— _essēs_],
  [S. 3], [— _ĕrăt_], [— _essĕt_],
  [P. 1], [_captī_ (-æ, -ă) _ĕrāmŭs_], [_captī_ (-æ, -ă) _essēmŭs_],
  [P. 2], [— _ĕrātĭs_], [— _essētĭs_],
  [P. 3], [— _ĕrant_], [— _essent_],
  table.cell(colspan: 3)[*Futur antérieur*],
  [], [J’aurai été pris (on m’aura pris)], [],
  [S. 1], [_captŭs_ (-ă, -um) _ĕrō_], [],
  [S. 2], [— _ĕrĭs_], [],
  [S. 3], [— _ĕrĭt_], [],
  [P. 1], [_captī_ (-æ, -ă) _ĕrĭmŭs_], [],
  [P. 2], [— _ĕrĭtĭs_], [],
  [P. 3], [— _ĕrunt_], [],
)

==== Impératif, infinitif, participe

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [], [Sois pris (maintenant)], [Être pris], [],
  [S.], [2 (_căpĕrĕ_)], [_cāpī_], [],
  [P.], [2 (_capĭmĭnĭ_)], [], [],
  [], [Sois pris (plus tard)], [Devoir être pris], [],
  [S.], [2 (_căpĕrĕ_)], [_captum_ (invariable) _īrī_], [],
  [P.], [2 (_capĭmĭnĭ_)], [], [],
  [], [], [Avoir été pris], [Pris, ayant été pris],
  [], [], [_captum_ (-am, -um) _essĕ_], [_captŭs_ (-ă, -um)],
)

==== Adjectif verbal

_Căpiendŭs_ (-ă, -um), qui doit être pris (qu’on doit prendre).

On conjugue sur _căpiŏr_ les verbes suivants :

- _Abjiciŏr_ (_abjectus sum_, _abjĭci_), je suis jeté (on me jette) ;
- _aspiciŏr_ (_aspectus sum_, _aspĭci_), je suis aperçu (on m’aperçoit) ;
- _confŏdiŏr_ (_confossus sum_, _confŏdi_), je suis percé (on me perce) ;
- _răpiŏr_ (_raptus sum_, _răpi_), je suis entraîné (on m’entraîne), etc.

=== #sect(245) QUATRIÈME CONJUGAISON. — VERBE

==== Verbe _audiŏr_, je suis entendu (on m’entend)

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  table.cell(colspan: 3)[*Présent*],
  [], [Je suis entendu (on m’entend)], [Que je sois entendu (qu’on m’entende)],
  [S. 1], [_audiŏr_], [_audiar_],
  [S. 2], [_audīrĭs_], [_audiārĭs_ ou _audiārĕ_],
  [S. 3], [_audītŭr_], [_audiātŭr_],
  [P. 1], [_audīmŭr_], [_audiāmŭr_],
  [P. 2], [_audīmĭnĭ_], [_audiāmĭnĭ_],
  [P. 3], [_audiuntŭr_], [_audiantŭr_],
  table.cell(colspan: 3)[*Imparfait*],
  [], [J’étais entendu (on m’entendait)], [Que je fusse entendu (qu’on m’entendît)],
  [S. 1], [_audiēbăr_], [_audīrĕr_],
  [S. 2], [_audiēbārĭs_ ou _audiēbārĕ_], [_audīrērĭs_ ou _audīrērĕ_],
  [S. 3], [_audiēbātŭr_], [_audīrētŭr_],
  [P. 1], [_audiēbāmŭr_], [_audīrēmŭr_],
  [P. 2], [_audiēbāmĭnĭ_], [_audīrēmĭnĭ_],
  [P. 3], [_audiēbantŭr_], [_audīrentŭr_],
  table.cell(colspan: 3)[*Futur*],
  [], [Je serai entendu (on m’entendra)], [],
  [S. 1], [_audiăr_], [],
  [S. 2], [_audiērĭs_ ou _audiērĕ_], [],
  [S. 3], [_audiētŭr_], [],
  [P. 1], [_audiēmŭr_], [],
  [P. 2], [_audiēmĭnĭ_], [],
  [P. 3], [_audientŭr_], [],
  table.cell(colspan: 3)[*Parfait ou passé*],
  [], [Je fus entendu (on m’entendit), etc.], [Que j’aie été entendu (qu’on m’ait entendu)],
  [S. 1], [_auditŭs_ (-ă, -um) _sum_], [_auditŭs_ (-ă, -um) _sim_],
  [S. 2], [— _ĕs_], [— _sīs_],
  [S. 3], [— _est_], [— _sit_],
  [P. 1], [_auditī_ (-æ, -ă) _sŭmŭs_], [_auditī_ (-æ, -ă) _sīmŭs_],
  [P. 2], [— _estĭs_], [— _sītĭs_],
  [P. 3], [— _sunt_], [— _sint_],
  table.cell(colspan: 3)[*Plus-que-parfait*],
  [], [J’avais été entendu (on m’avait entendu)], [Que j’eusse été entendu (qu’on m’eût entendu)],
  [S. 1], [_auditŭs_ (-ă, -um) _ĕram_], [_auditŭs_ (-ă, -um) _essĕm_],
  [S. 2], [— _ĕrās_], [— _essēs_],
  [S. 3], [— _ĕrăt_], [— _essĕt_],
  [P. 1], [_auditī_ (-æ, -ă) _ĕrāmŭs_], [_auditī_ (-æ, -ă) _essēmŭs_],
  [P. 2], [— _ĕrātĭs_], [— _essētĭs_],
  [P. 3], [— _ĕrant_], [— _essent_],
  table.cell(colspan: 3)[*Futur antérieur*],
  [], [J’aurai été entendu (on m’aura entendu)], [],
  [S. 1], [_auditŭs_ (-ă, -um) _ĕrō_], [],
  [S. 2], [— _ĕrĭs_], [],
  [S. 3], [— _ĕrĭt_], [],
  [P. 1], [_auditī_ (-æ, -ă) _ĕrĭmŭs_], [],
  [P. 2], [— _ĕrĭtĭs_], [],
  [P. 3], [— _ĕrunt_], [],
)

==== Impératif, infinitif, participe

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [], [Sois entendu (maintenant)], [Être entendu], [],
  [S.], [2 (_audīrĕ_)], [_audīrī_], [],
  [P.], [2 (_audīmĭnī_)], [], [],
  [], [Sois entendu (plus tard)], [Devoir être entendu], [],
  [S.], [2 (_audīrĕ_)], [_auditum_ (invariable) _īrī_], [],
  [P.], [2 (_audīmĭnī_)], [], [],
  [], [], [Avoir été entendu], [Entendu, ayant été entendu],
  [], [], [_auditum_ (-am, -um) _essĕ_], [_auditŭs_ (-ă, -um)],
)

==== Adjectif verbal

_Audiendŭs_ (-ă, -um), qui doit être entendu (qu’on doit entendre).

On conjugue sur _audiŏr_ les verbes suivants :

- _Lēnĭŏr_, je suis adouci (on m’adoucit) ;
- _mollĭŏr_, je suis attendri (on m’attendrit) ;
- _pūnĭŏr_, je suis puni (on me punit), etc.

#sect(246) *Observations sur les formes du passif.* — 1° À l’indicatif présent, imparfait ou futur, au subjonctif présent ou imparfait, il est aisé de tirer _mécaniquement_ chaque forme passive de la forme active correspondante en remplaçant :

- Au singulier, 1#super[re] personne : _o_ par _or_ ; _m_ par _r_ ;
- Au singulier, 2#super[e] personne : _s_ par _ris_ ou _re_ ;
- Au singulier, 3#super[e] personne : _t_ par _tur_ ;
- Au pluriel, 1#super[re] personne : _mus_ par _mur_ ;
- Au pluriel, 2#super[e] personne : _tis_ par _mini_ ;
- Au pluriel, 3#super[e] personne : _nt_ par _ntur_.

#remarque[À l’indicatif présent on ne trouve que très rarement la seconde personne du singulier en _-re_, au lieu de _-ris_. _Dicere_ (au lieu de _diceris_), tu es dit, qu’on trouve dans Phèdre (III, 17, 11), est exceptionnel.]

2° À l’_impératif_, la deuxième personne du singulier est semblable à l’infinitif actif.

- Ex. : _amārĕ_, _dēlērĕ_, _lĕgĕrĕ_, _căpĕrĕ_, _audīrĕ_.

La deuxième personne du pluriel est semblable à la deuxième personne du pluriel de l’indicatif présent passif.

- Ex. : _ămāmĭnī_, _dēlēmĭnī_, _lĕgĭmĭnī_, _căpĭmĭnī_, _audīmĭnī_.

Au passif les mêmes formes servent à la fois d’impératif présent et d’impératif futur.

#remarque[L’impératif passif est à peu près _inusité_, peut-être simplement parce qu’on n’a guère occasion de l’employer.

On commande à quelqu’un d’_aimer_, de _détruire_, etc. ; on ne lui commande pas d’être aimé, d’être détruit.]

3° L’infinitif peut se tirer mécaniquement de l’infinitif actif, en remplaçant :

- _ārĕ_ par _ārī_ ;
- _ērĕ_ — _ērī_ ;
- _ĕrĕ_ — _ī_ ;
- _īrĕ_ — _īrī_.

4° L’adjectif verbal se tire du gérondif, en remplaçant _-ndum_ par _-ndus_, _-nda_, _-ndum_.

5° Le participe passé peut se tirer mécaniquement du supin, en remplaçant _um_ par _us_.

6° Le parfait (ou passé) de l’indicatif se compose du participe passé du verbe à conjuguer joint à l’indicatif présent du verbe _sum_.

De même, le plus-que-parfait de l’indicatif, le futur antérieur, le parfait du subjonctif, le plus-que-parfait du subjonctif et le parfait de l’infinitif se composent du participe passé joint à :

#table(
  columns: (auto, auto),
  stroke: none,
  [le _plus-que-parfait_ de l’indicatif], [_eram_],
  [le _futur antérieur_], [_ero_],
  [le _parfait_ du subjonctif], [_sim_],
  [le _plus-que-parfait_ du subjonctif], [_essem_],
  [le _parfait_ de l’infinitif], [_esse_],
)

#remarque[Certains auteurs remplacent quelquefois :

#table(
  columns: (auto, auto, auto),
  stroke: none,
  align: (left, center, left),
  [_amatus_ _sum_], [par], [_amatus_ _fui_],
  [— _eram_], [—], [— _fueram_],
  [— _ero_], [—], [— _fuero_],
  [— _sim_], [—], [— _fuerim_],
  [— _essem_], [—], [— _fuissem_],
  [_amatum_ _esse_], [—], [_amatum_ _fuisse_],
)

Mais cet usage n’est pas très bon. On doit tout particulièrement éviter _amatus fui_ et _amatum fuisse_, qui se trouvent uniquement chez des auteurs peu corrects.]

7° Le futur de l’infinitif se compose du supin en _-um_ accompagné du mot _iri_.

== EMPLOI DES FORMES DU PASSIF

#sect(247) *_Amor a patre._* — _Domus saxo quadrato ædificata est._ — « Je suis aimé de mon père » signifie : « mon père m’aime. » On traduira donc en latin par le présent de l’indicatif : _amor a patre_.

Au contraire : « cette maison est bâtie en pierre de taille » signifie : « on a bâti cette maison en pierre de taille. » On traduira donc par le parfait de l’indicatif : _hæc domus saxo quadrato ædificata est_.

De même : « j’étais aimé de mon père » signifie : « mon père m’aimait », et il faudra traduire par : _amabar a patre_.

Au contraire : « cette maison était bâtie en pierre de taille, » signifie : « on avait bâti cette maison en pierre de taille, » et il faudra traduire par : _hæc domus saxo quadrato ædificata erat_.

*Règle.* — Pour savoir par quel temps du passif latin on doit traduire le passif français, il faut tourner la phrase par l’actif.

#sect(248) *Se lavat.* — _Domus in hac regione cito ædificantur._

- « Je me baigne » se rend en latin par _me lavo_,
- « Tu te baignes » — — _te lavas_,
- « Il se baigne » — — _se lavat_, etc.,

parce que ces expressions signifient que le sujet fait l’action sur lui-même.

Mais une phrase comme : « Les maisons se bâtissent vite dans ce pays » signifie : « Les maisons sont bâties vite » (c’est-à-dire, on les bâtit vite).

On traduira donc par _domus in hac regione cito ædificantur_.

*Règle.* — Si le verbe français accompagné du pronom réfléchi équivaut à un passif, il faut employer le passif en latin.

#remarque[
I. Le passif de certains verbes s’emploie dans un sens réfléchi. Ainsi « se donner à quelqu’un » peut se dire _dedi_, au lieu de _se dedere_ ; « se justifier » peut se dire _purgari_, au lieu de _se purgare_. De même _exerceri_ peut signifier « s’exercer », _satiari_, « se rassasier », etc.

- Ex. : _Satiatur ipsa et torquet convivam fame_, (la cigogne) se rassasie elle-même et torture son convive par la faim. (Phèdre, _Fables_, I, 26, 9.)

II. Quelques-uns de ces passifs employés dans un sens réfléchi peuvent avoir un participe présent et un gérondif à sens réfléchi.

- Ex. : Aspis, l’apercevant de loin qui se précipitait sur lui, _quem procul Aspis conspiciens ad se ferentem_. (Nep., _Datam._, 4, 5.)
- Pour se baigner, _lavandi causa_. (T.-Liv. xxv, 17, 1.)

_Ferens_ est le participe de _feror_, je me précipite, et _lavandi_ le gérondif de _lavor_, je me baigne.

III. Dans la langue poétique seulement, un certain nombre de participes passés, qui, dans la langue ordinaire, ont le sens passif, sont employés avec le sens du moyen grec, comme le seraient des participes de sens actif accompagnés d’un pronom réfléchi au datif.

- Ex. : S’étant frappé la poitrine, _percussæ pectora_. (Virg., _Æn._, xi, 877.)
]

#sect(249) *_Amanda est virtus._* — « La vertu doit être aimée » ou « il faut aimer la vertu », se dit en latin : _amanda est virtus_ (m. à m. : la vertu est devant être aimée).

« Carthage devra être détruite », ou « il faudra détruire Carthage », se dit : _delenda erit Carthago_ (m. à m. : Carthage sera devant être détruite).

*Règle.* — L’idée d’obligation, de devoir se rend par le verbe _sum_ accompagné de l’adjectif verbal en _-ndus, -nda, -ndum_.

#sect(250) *_Cupidus videndæ urbis._* — « Désireux de voir » se traduit par _cupidus videndi_.

« Désireux de voir la ville » peut se rendre par _cupidus videndi urbem_.

Mais on dit ordinairement : _cupidus videndæ urbis_.

*Règle.* — Le gérondif accompagné d’un complément direct se remplace ordinairement par l’adjectif verbal en _-ndus, -nda, -ndum_.

Le mot qui devait être le complément du gérondif se met alors au cas où l’on aurait mis le gérondif, et l’adjectif verbal s’accorde avec ce mot.

Dans cet emploi, l’adjectif verbal en _-ndus_ ne marque aucune idée d’obligation ; _cupidus videndæ urbis_ peut se traduire mot à mot : « Désireux de la ville étant vue. »

#remarque[
On n’emploie _jamais_ le gérondif, mais on tourne _nécessairement_ par l’adjectif verbal en _-ndus, -nda, -ndum_ :

1° Quand l’adjectif verbal doit être au _datif_ ou à l’_accusatif_.

- Ex. : Impuissant à supporter un fardeau, _impar sustinendo oneri_.
- Pour terminer cette affaire, _ad eam rem conficiendam_.

2° Quand il doit être à l’_ablatif_ précédé d’une préposition.

- Ex. : Il passe son temps à lire des livres, _tempus consumit in libris legendis_.

Mais, quand le gérondif est à l’ablatif non précédé d’une préposition, il peut être accompagné d’un complément d’objet direct. On dira généralement _multis libris legendis doctus evasit_ (cf. § 236), mais on peut dire aussi : _multos libros legendo_.
]

=== MANIÈRE DE RENDRE « on »

#sect(251) La troisième personne du singulier de tous les temps du passif s’emploie sans sujet pour rendre l’idée du pronom français _on_.

- Ex. : On aime, _amatur_.
- On lisait, _legebatur_.
- On entendra, _audietur_.

C’est ce qu’on appelle le _passif impersonnel_.

#sect(252) En pareil cas, dans les temps composés, le participe passé est au neutre.

- Ex. : _Auditum est_, on a entendu ;
- _Lectum erat_, on avait lu, etc.

#sect(253) *_Tibi nocetur._* — Ce passif impersonnel existe même pour les verbes intransitifs.

- Ex. : On te nuit, _tibi nocetur_.
- On me porte envie, _mihi invidetur_.

#remarque[
I. Le sujet logique d’où part l’action marquée par le verbe impersonnel peut être signifié par _ab_ avec l’ablatif.

- Ex. : Comme il y avait de la résistance de la part de Cotta… _cum a Cotta resisteretur_. (Cæs., _B. G._, V, 30, 1.)

II. On ne peut pas se servir du passif impersonnel lorsque les expressions « _on aime_, _on lisait_ », etc., sont accompagnées d’un complément d’objet direct.

- « _On aime_ les gens de bien » équivaut à : « les gens de bien _sont aimés_ », _boni amantur_.
- « _On lisait_ les livres » équivaut à : « les livres _étaient lus_, » _libri legebantur_.

III. L’idée de notre pronom _on_ se rend encore :

1° Par la troisième personne du pluriel de l’actif (en sous-entendant _homines_) dans les expressions _ajunt_, _dicunt_, _ferunt_, _tradunt_, etc., signifiant : « on dit, on rapporte que… » ;

2° Par la première personne du pluriel de l’actif, quand il s’agit de choses qu’on veut appliquer à tout le monde, y compris soi-même.

- Ex. : On loue souvent la vertu, on la pratique rarement (entendez : nous louons souvent la vertu, nous la pratiquons rarement), _laudamus virtutem sæpe, raro colimus_.

3° Par le pronom indéfini _quis_, quand « on » équivaut à « quelqu’un ».

- Ex. : On dira ce qu’on voudra, _narrabit (sous-entendu quis) quod quis voluerit_. (Phèdre, _Fables_, III, 17, 8.)

4° Par la deuxième personne du singulier du _subjonctif_, quand ce qu’on dit peut s’appliquer, à la rigueur, à la personne à qui l’on parle.

- Ex. : Un homme de bien devient moins zélé à faire le bien, quand on le néglige (quand vous le négligez), _bonus segnior fit, ubi eum neglegas_.

_Ubi_ gouverne l’_indicatif_ ; mais, quand on veut rendre l’idée de « on » par la deuxième personne, c’est le _subjonctif_ qu’on emploie. On dirait au contraire : _bonus segnior fit, ubi neglegitur_, ou : _ubi eum neglegimus_.
]

#sect(254) *_Nemini nocendum est._* — Le neutre singulier de l’adjectif verbal en _-ndus_, joint à la troisième personne du singulier des divers temps du verbe _sum_, s’emploie sans sujet comme _passif impersonnel_.

- Ex. : On doit aimer (il faut aimer), _amandum est_.
- On devra lire (il faudra lire), _legendum erit_.
- On ne doit nuire (il ne faut nuire) à personne, _nemini nocendum est_.

Mais, si les expressions françaises « on doit aimer…, on doit lire… », etc., sont accompagnées d’un complément d’objet direct, on ne peut pas se servir du passif impersonnel.

- Ex. : On doit aimer les gens de bien, _boni amandi sunt_.
- On doit lire les bons livres, _boni libri legendi sunt_.

#sect(255) *Ellipse du verbe _sum_ au passif.* — On peut sous-entendre les troisièmes personnes _est_, _sunt_, à côté du participe passé ou de l’adjectif verbal en _-ndus_.

- Ex. : Une grande partie des troupes fut taillée en pièces, _magna pars copiarum cæsa_ (sous-ent. _est_).
- Il ne faut nuire à personne, _nemini nocendum_ (sous-ent. _est_).

De même on sous-entend assez souvent _esse_ à l’infinitif passé passif.

- Ex. : Je me réjouis d’avoir été dédaigné, _me contemptum_ (sous-ent. _esse_) _gaudeo_. (Phèdre, _Fables_, II, 7, 11.)

Enfin l’infinitif _esse_ peut être omis à côté de l’adjectif verbal en _-ndus_.

- Ex. : Je suis d’avis qu’il faut détruire Carthage, _censeo Carthaginem delendam_ (sous-ent. _esse_).

== VOIX DÉPONENTE

#sect(256) Certains verbes transitifs ou intransitifs ont la forme du passif, quoiqu’ils n’en aient pas le sens ; ces verbes appartiennent à la _voix déponente_.

- Ex. : _Imitor_, j’imite (verbe transitif).
- _Nascor_, je nais (verbe intransitif).

#sect(257) La voix déponente possède un participe passé qui a le sens actif.

- _Imitatus_, ayant imité ; _imitatus sum_, je suis ayant imité (j’ai imité).
- _Pollicitus_, ayant promis ; _pollicitus eram_, j’étais ayant promis (j’avais promis).
- _Secutus_, ayant suivi ; _secutus ero_, je serai ayant suivi (j’aurai suivi).

#sect(258) La voix déponente possède en outre, comme la voix active, un _participe présent_, un _participe futur_, un _gérondif_ et un _supin_.

#sect(259) À la voix déponente, les verbes transitifs ont un adjectif verbal en _-ndus, -nda, -ndum_, comme les verbes conjugués à la voix passive.

- Ex. : _Imitandus_, qui doit être imité.

Cette forme a donc, seule de toutes les formes déponentes, le sens passif.

#sect(260) *PREMIÈRE CONJUGAISON.*

#align(center)[#table(
  columns: (auto, 1fr, 1fr),
  align: (x, y) => if x == 0 { left } else { center },
  table.header([], [*Indicatif*], [*Subjonctif*]),
  table.cell(colspan: 3)[*Présent* — _J’imite._ / _Que j’imite._],
  [S. 1], [ĭmĭtŏr], [imitĕr],
  [S. 2], [imitāris], [imitēris ou imitēre],
  [S. 3], [imitātur], [imitētur],
  [P. 1], [imitāmur], [imitēmur],
  [P. 2], [imitāmini], [imitēmini],
  [P. 3], [imitantur], [imitentur],
  table.cell(colspan: 3)[*Imparfait* — _J’imitais._ / _Que j’imitasse._],
  [S. 1], [imitābar], [imitārer],
  [S. 2], [imitābāris ou imitābāre], [imitārēris ou imitārēre],
  [S. 3], [imitābātur], [imitārētur],
  [P. 1], [imitābāmur], [imitārēmur],
  [P. 2], [imitābāmini], [imitārēmini],
  [P. 3], [imitabantur], [imitarentur],
  table.cell(colspan: 3)[*Futur* — _J’imiterai._],
  [S. 1], [imitābor], [],
  [S. 2], [imitābĕris ou imitābĕre], [],
  [S. 3], [imitābĭtur], [],
  [P. 1], [imitābĭmur], [],
  [P. 2], [imitābĭmini], [],
  [P. 3], [imitabuntur], [],
  table.cell(colspan: 3)[*Parfait ou passé* — _J’imitai._ / _Que j’aie imité._],
  [S. 1], [imitātus (-ă, -um) sum], [imitātus (-ă, -um) sim],
  [S. 2], [— — es], [— — sis],
  [S. 3], [— — est], [— — sit],
  [P. 1], [imitāti (-æ, -ă) sumus], [imitāti (-æ, -ă) simus],
  [P. 2], [— — estis], [— — sitis],
  [P. 3], [— — sunt], [— — sint],
  table.cell(colspan: 3)[*Plus-que-parfait* — _J’avais imité._ / _Que j’eusse imité._],
  [S. 1], [imitātus (-ă, -um) eram], [imitātus (-ă, -um) essem],
  [S. 2], [— — erās], [— — essēs],
  [S. 3], [— — erat], [— — esset],
  [P. 1], [imitāti (-æ, -ă) erāmus], [imitāti (-æ, -ă) essēmus],
  [P. 2], [— — erātis], [— — essētis],
  [P. 3], [— — erant], [— — essent],
  table.cell(colspan: 3)[*Futur antérieur* — _J’aurai imité._],
  [S. 1], [imitātus (-ă, -um) erō], [],
  [S. 2], [— — eris], [],
  [S. 3], [— — erit], [],
  [P. 1], [imitāti (-æ, -ă) erimus], [],
  [P. 2], [— — eritis], [],
  [P. 3], [— — erunt], [],
)]

*Verbe _imitor_, j’imite.*

#align(center)[#table(
  columns: (auto, 1fr, 1fr, 1fr),
  align: (x, y) => if x == 0 { left } else { center },
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [Présent], [Maintenant : S. 2 imitāre ; P. 2 imitāmini], [imitārī _(imiter)_], [imitans, gén. -antis _(imitant)_],
  [Futur], [Plus tard : S. 2 imitāre ; P. 2 imitāmini], [imitātūrum (-am, -um) esse _(devoir imiter)_], [imitātūrus (-ă, -um) _(disposé à imiter, devant imiter)_],
  [Parfait], [—], [imitātum (-am, -um) esse _(avoir imité)_], [imitātus (-ă, -um) _(ayant imité)_],
)]

*Gérondif.*

- Acc. (ad) _imitandum_, (pour) imiter ;
- Gén. _imitandi_, d’imiter ;
- Dat. _imitandō_, à imiter ;
- Abl. _imitandō_, par le fait d’imiter (en imitant).

*Supin.*

- 1 _imitatum_, imiter (pour imiter) ;
- 2 _imitātū_, à imiter.

*Adjectif verbal.* _Imitandus_ (-ă, -um), qui doit être imité (qu’on doit imiter).

On conjugue sur _imitor_ les verbes suivants : _hortŏr_, trans., j’exhorte ; — _mirŏr_, trans., j’admire ; — _vĕnĕrŏr_, trans., je respecte ; — _vēnŏr_, intrans., je chasse.

#sect(261) *DEUXIÈME CONJUGAISON.*

#align(center)[#table(
  columns: (auto, 1fr, 1fr),
  align: (x, y) => if x == 0 { left } else { center },
  table.header([], [*Indicatif*], [*Subjonctif*]),
  table.cell(colspan: 3)[*Présent* — _Je promets._ / _Que je promette._],
  [S. 1], [pollicēor], [polliceār],
  [S. 2], [pollicēris], [polliceāris ou polliceāre],
  [S. 3], [pollicētur], [polliceātur],
  [P. 1], [pollicēmur], [polliceāmur],
  [P. 2], [pollicēmini], [polliceāmini],
  [P. 3], [pollicentur], [polliceantur],
  table.cell(colspan: 3)[*Imparfait* — _Je promettais._ / _Que je promisse._],
  [S. 1], [pollicēbar], [pollicērer],
  [S. 2], [pollicēbāris ou pollicēbāre], [pollicērēris ou pollicērēre],
  [S. 3], [pollicēbātur], [pollicērētur],
  [P. 1], [pollicēbāmur], [pollicērēmur],
  [P. 2], [pollicēbāmini], [pollicērēmini],
  [P. 3], [pollicēbantur], [pollicērentur],
  table.cell(colspan: 3)[*Futur* — _Je promettrai._],
  [S. 1], [pollicēbor], [],
  [S. 2], [pollicēbĕris ou pollicēbĕre], [],
  [S. 3], [pollicēbĭtur], [],
  [P. 1], [pollicēbĭmur], [],
  [P. 2], [pollicēbĭmini], [],
  [P. 3], [pollicēbuntur], [],
  table.cell(colspan: 3)[*Parfait ou passé* — _Je promis._ / _Que j’aie promis._],
  [S. 1], [pollicitus (-a, -um) sum], [pollicitus (-a, -um) sim],
  [S. 2], [— — es], [— — sis],
  [S. 3], [— — est], [— — sit],
  [P. 1], [pollicīti (-æ, -a) sumus], [pollicīti (-æ, -a) simus],
  [P. 2], [— — estis], [— — sitis],
  [P. 3], [— — sunt], [— — sint],
  table.cell(colspan: 3)[*Plus-que-parfait* — _J’avais promis._ / _Que j’eusse promis._],
  [S. 1], [pollicitus (-a, -um) eram], [pollicitus (-a, -um) essem],
  [S. 2], [— — erās], [— — essēs],
  [S. 3], [— — erat], [— — esset],
  [P. 1], [pollicīti (-æ, -a) erāmus], [pollicīti (-æ, -a) essēmus],
  [P. 2], [— — erātis], [— — essētis],
  [P. 3], [— — erant], [— — essent],
  table.cell(colspan: 3)[*Futur antérieur* — _J’aurai promis._],
  [S. 1], [pollicitus (-a, -um) erō], [],
  [S. 2], [— — eris], [],
  [S. 3], [— — erit], [],
  [P. 1], [pollicīti (-æ, -a) erimus], [],
  [P. 2], [— — eritis], [],
  [P. 3], [— — erunt], [],
)]

*Verbe _pollicēor_, je promets.*

#align(center)[#table(
  columns: (auto, 1fr, 1fr, 1fr),
  align: (x, y) => if x == 0 { left } else { center },
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [Présent], [Maintenant : S. 2 pollicēre ; P. 2 pollicēmini], [pollicēri _(promettre)_], [pollicens, gén. -entis _(promettant)_],
  [Futur], [Plus tard : S. 2 pollicēre ; P. 2 pollicēmini], [pollicitūrum (-am, -um) esse _(devoir promettre)_], [pollicitūrus (-ă, -um) _(disposé à promettre, devant promettre)_],
  [Parfait], [—], [pollicitum (-am, -um) esse _(avoir promis)_], [pollicitus (-ă, -um) _(ayant promis)_],
)]

*Gérondif.*

- Acc. (ad) _pollicendum_, (pour) promettre ;
- Gén. _pollicendi_, de promettre ;
- Dat. _pollicendō_, à promettre ;
- Abl. _pollicendō_, par le fait de promettre (en promettant).

*Supin.*

- 1 _pollicitum_, promettre (pour promettre) ;
- 2 _pollicitū_, à promettre.

*Adjectif verbal.* _Pollicendus_ (-ă, -um), qui doit être promis (qu’on doit promettre).

On conjugue sur _pollicēor_ les verbes suivants : _merēor_, trans., je mérite ; — _vereor_, trans., je crains.

#sect(262) *Troisième conjugaison. — Premier type.* — Verbe _sequor_, je suis.

#table(
  columns: (auto, auto, 1fr, 1fr),
  table.header([], [], [*Indicatif*], [*Subjonctif*]),
  table.cell(rowspan: 7)[*Présent*], [], [_Je suis_], [_Que je suive_],
  [S. 1], [_sequor_], [_sequar_],
  [S. 2], [_sequĕris_], [_sequāris_ ou _sequāre_],
  [S. 3], [_sequitur_], [_sequātur_],
  [P. 1], [_sequimur_], [_sequāmur_],
  [P. 2], [_sequimini_], [_sequāmini_],
  [P. 3], [_sequuntur_], [_sequantur_],
  table.cell(rowspan: 7)[*Imparfait*], [], [_Je suivais_], [_Que je suivisse_],
  [S. 1], [_sequēbar_], [_sequĕrer_],
  [S. 2], [_sequēbāris_ ou _sequēbāre_], [_sequĕrēris_ ou _sequĕrēre_],
  [S. 3], [_sequēbātur_], [_sequĕrētur_],
  [P. 1], [_sequēbāmur_], [_sequĕrēmur_],
  [P. 2], [_sequēbāmini_], [_sequĕrēmini_],
  [P. 3], [_sequēbantur_], [_sequĕrentur_],
  table.cell(rowspan: 7)[*Futur*], [], [_Je suivrai_], [],
  [S. 1], [_sequar_], [],
  [S. 2], [_sequēris_ ou _sequēre_], [],
  [S. 3], [_sequētur_], [],
  [P. 1], [_sequēmur_], [],
  [P. 2], [_sequēmini_], [],
  [P. 3], [_sequentur_], [],
  table.cell(rowspan: 7)[*Parfait*], [], [_Je suivis_], [_Que j’aie suivi_],
  [S. 1], [_secūtus (-a, -um) sum_], [_secūtus (-a, -um) sim_],
  [S. 2], [— _es_], [— _sis_],
  [S. 3], [— _est_], [— _sit_],
  [P. 1], [_secūti (-ae, -a) sumus_], [_secūti (-ae, -a) simus_],
  [P. 2], [— _estis_], [— _sitis_],
  [P. 3], [— _sunt_], [— _sint_],
  table.cell(rowspan: 7)[*Plus-que-parfait*], [], [_J’avais suivi_], [_Que j’eusse suivi_],
  [S. 1], [_secūtus (-a, -um) eram_], [_secūtus (-a, -um) essem_],
  [S. 2], [— _erās_], [— _essēs_],
  [S. 3], [— _erat_], [— _esset_],
  [P. 1], [_secūti (-ae, -a) erāmus_], [_secūti (-ae, -a) essēmus_],
  [P. 2], [— _erātis_], [— _essētis_],
  [P. 3], [— _erant_], [— _essent_],
  table.cell(rowspan: 7)[*Futur antérieur*], [], [_J’aurai suivi_], [],
  [S. 1], [_secūtus (-a, -um) erō_], [],
  [S. 2], [— _eris_], [],
  [S. 3], [— _erit_], [],
  [P. 1], [_secūti (-ae, -a) erimus_], [],
  [P. 2], [— _eritis_], [],
  [P. 3], [— _erunt_], [],
)

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [*Présent*], [_Suis_ (maintenant) \ 2 S. _sequĕre_ \ 2 P. _sequimini_], [_Suivre_ : _sequī_], [_Suivant_ : _sequens_, gén. _-entis_],
  [*Futur*], [_Suis_ (plus tard) \ 2 S. _sequĕre_ \ 2 P. _sequimini_], [_Devoir suivre_ : _secūtūrum (-am, -um) esse_], [_Disposé à suivre, devant suivre_ : _secūtūrus (-a, -um)_],
  [*Passé*], [], [_Avoir suivi_ : _secūtum (-am, -um) esse_], [_Ayant suivi_ : _secūtus (-a, -um)_],
)

- Gérondif : _Acc._ (ad) _sequendum_, (pour) suivre ; _Gén._ _sequendī_, de suivre ; _Dat._ _sequendō_, à suivre ; _Abl._ _sequendō_, par le fait de suivre (en suivant).
- Supin : 1 _secūtum_, suivre (pour suivre) ; 2 _secūtū_, à suivre.

Adjectif verbal : _sequendus (-a, -um)_, qui doit être suivi (qu’on doit suivre).

On conjugue sur _sequor_ les verbes suivants :

- _loqui_ (_loquor_, _locūtus sum_), intrans., parler ;
- _nasci_ (_nascor_, _nātus sum_), intrans., naître ;
- _ūti_ (_ūtor_, _ūsus sum_), intrans., se servir.

#sect(263) *Troisième conjugaison. — Second type.* — Verbe _patior_, je souffre.

#table(
  columns: (auto, auto, 1fr, 1fr),
  table.header([], [], [*Indicatif*], [*Subjonctif*]),
  table.cell(rowspan: 7)[*Présent*], [], [_Je souffre_], [_Que je souffre_],
  [S. 1], [_patior_], [_patiar_],
  [S. 2], [_patĕris_], [_patiāris_ ou _patiāre_],
  [S. 3], [_patitur_], [_patiātur_],
  [P. 1], [_patimur_], [_patiāmur_],
  [P. 2], [_patimini_], [_patiāmini_],
  [P. 3], [_patiuntur_], [_patiantur_],
  table.cell(rowspan: 7)[*Imparfait*], [], [_Je souffrais_], [_Que je souffrisse_],
  [S. 1], [_patiēbar_], [_patĕrer_],
  [S. 2], [_patiēbāris_ ou _patiēbāre_], [_patĕrēris_ ou _patĕrēre_],
  [S. 3], [_patiēbātur_], [_patĕrētur_],
  [P. 1], [_patiēbāmur_], [_patĕrēmur_],
  [P. 2], [_patiēbāmini_], [_patĕrēmini_],
  [P. 3], [_patiēbantur_], [_patĕrentur_],
  table.cell(rowspan: 7)[*Futur*], [], [_Je souffrirai_], [],
  [S. 1], [_patiar_], [],
  [S. 2], [_patiēris_ ou _patiēre_], [],
  [S. 3], [_patiētur_], [],
  [P. 1], [_patiēmur_], [],
  [P. 2], [_patiēmini_], [],
  [P. 3], [_patientur_], [],
  table.cell(rowspan: 7)[*Parfait*], [], [_Je souffris_], [_Que j’aie souffert_],
  [S. 1], [_passus (-a, -um) sum_], [_passus (-a, -um) sim_],
  [S. 2], [— _es_], [— _sis_],
  [S. 3], [— _est_], [— _sit_],
  [P. 1], [_passi (-ae, -a) sumus_], [_passi (-ae, -a) simus_],
  [P. 2], [— _estis_], [— _sitis_],
  [P. 3], [— _sunt_], [— _sint_],
  table.cell(rowspan: 7)[*Plus-que-parfait*], [], [_J’avais souffert_], [_Que j’eusse souffert_],
  [S. 1], [_passus (-a, -um) eram_], [_passus (-a, -um) essem_],
  [S. 2], [— _erās_], [— _essēs_],
  [S. 3], [— _erat_], [— _esset_],
  [P. 1], [_passi (-ae, -a) erāmus_], [_passi (-ae, -a) essēmus_],
  [P. 2], [— _erātis_], [— _essētis_],
  [P. 3], [— _erant_], [— _essent_],
  table.cell(rowspan: 7)[*Futur antérieur*], [], [_J’aurai souffert_], [],
  [S. 1], [_passus (-a, -um) erō_], [],
  [S. 2], [— _eris_], [],
  [S. 3], [— _erit_], [],
  [P. 1], [_passi (-ae, -a) erimus_], [],
  [P. 2], [— _eritis_], [],
  [P. 3], [— _erunt_], [],
)

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [*Présent*], [_Souffre_ (maintenant) \ 2 S. _patĕre_ \ 2 P. _patimini_], [_Souffrir_ : _patī_], [_Souffrant_ : _patiēns_, gén. _-entis_],
  [*Futur*], [_Souffre_ (plus tard) \ 2 S. _patĕre_ \ 2 P. _patimini_], [_Devoir souffrir_ : _passūrum (-am, -um) esse_], [_Disposé à souffrir, devant souffrir_ : _passūrus (-a, -um)_],
  [*Passé*], [], [_Avoir souffert_ : _passum (-am, -um) esse_], [_Ayant souffert_ : _passus (-a, -um)_],
)

- Gérondif : _Acc._ (ad) _patiendum_, (pour) souffrir ; _Gén._ _patiendī_, de souffrir ; _Dat._ _patiendō_, à souffrir ; _Abl._ _patiendō_, par le fait de souffrir (en souffrant).
- Supin : 1 _passum_, souffrir (pour souffrir) ; 2 _passū_, à souffrir.

Adjectif verbal : _patiendus (-a, -um)_, qui doit être souffert (qu’on doit souffrir).

On conjugue sur _patior_ les verbes suivants :

- _aggredī_ (_aggredior_, _aggressus sum_), trans., attaquer ;
- _congredī_ (_congredior_, _congressus sum_), intrans., se rencontrer avec, en venir aux mains avec.

#sect(264) *Quatrième conjugaison.* — Verbe _partior_, je partage.

#table(
  columns: (auto, auto, 1fr, 1fr),
  table.header([], [], [*Indicatif*], [*Subjonctif*]),
  table.cell(rowspan: 7)[*Présent*], [], [_Je partage_], [_Que je partage_],
  [S. 1], [_partiōr_], [_partiar_],
  [S. 2], [_partīris_], [_partiāris_ ou _partiāre_],
  [S. 3], [_partitur_], [_partiātur_],
  [P. 1], [_partimur_], [_partiāmur_],
  [P. 2], [_partimini_], [_partiāmini_],
  [P. 3], [_partiuntur_], [_partiantur_],
  table.cell(rowspan: 7)[*Imparfait*], [], [_Je partageais_], [_Que je partageasse_],
  [S. 1], [_partiēbar_], [_partīrer_],
  [S. 2], [_partiēbāris_ ou _partiēbāre_], [_partīrēris_ ou _partīrēre_],
  [S. 3], [_partiēbātur_], [_partīrētur_],
  [P. 1], [_partiēbāmur_], [_partīrēmur_],
  [P. 2], [_partiēbāmini_], [_partīrēmini_],
  [P. 3], [_partiēbantur_], [_partīrentur_],
  table.cell(rowspan: 7)[*Futur*], [], [_Je partagerai_], [],
  [S. 1], [_partiar_], [],
  [S. 2], [_partiēris_ ou _partiēre_], [],
  [S. 3], [_partiētur_], [],
  [P. 1], [_partiēmur_], [],
  [P. 2], [_partiēmini_], [],
  [P. 3], [_partientur_], [],
  table.cell(rowspan: 7)[*Parfait*], [], [_Je partageai_], [_Que j’aie partagé_],
  [S. 1], [_partītus (-a, -um) sum_], [_partītus (-a, -um) sim_],
  [S. 2], [— _es_], [— _sis_],
  [S. 3], [— _est_], [— _sit_],
  [P. 1], [_partīti (-ae, -a) sumus_], [_partīti (-ae, -a) simus_],
  [P. 2], [— _estis_], [— _sitis_],
  [P. 3], [— _sunt_], [— _sint_],
  table.cell(rowspan: 7)[*Plus-que-parfait*], [], [_J’avais partagé_], [_Que j’eusse partagé_],
  [S. 1], [_partītus (-a, -um) eram_], [_partītus (-a, -um) essem_],
  [S. 2], [— _erās_], [— _essēs_],
  [S. 3], [— _erat_], [— _esset_],
  [P. 1], [_partīti (-ae, -a) erāmus_], [_partīti (-ae, -a) essēmus_],
  [P. 2], [— _erātis_], [— _essētis_],
  [P. 3], [— _erant_], [— _essent_],
  table.cell(rowspan: 7)[*Futur antérieur*], [], [_J’aurai partagé_], [],
  [S. 1], [_partītus (-a, -um) erō_], [],
  [S. 2], [— _eris_], [],
  [S. 3], [— _erit_], [],
  [P. 1], [_partīti (-ae, -a) erimus_], [],
  [P. 2], [— _eritis_], [],
  [P. 3], [— _erunt_], [],
)

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [*Présent*], [_Partage_ (maintenant) \ 2 S. _partire_ \ 2 P. _partimini_], [_Partager_ : _partīrī_], [_Partageant_ : _partiēns_, gén. _-entis_],
  [*Futur*], [_Partage_ (plus tard) \ 2 S. _partire_ \ 2 P. _partimini_], [_Devoir partager_ : _partītūrum (-am, -um) esse_], [_Disposé à partager, devant partager_ : _partītūrus (-a, -um)_],
  [*Passé*], [], [_Avoir partagé_ : _partītum (-am, -um) esse_], [_Ayant partagé_ : _partītus (-a, -um)_],
)

- Gérondif : _Acc._ (ad) _partiendum_, (pour) partager ; _Gén._ _partiendī_, de partager ; _Dat._ _partiendō_, à partager ; _Abl._ _partiendō_, par le fait de partager (en partageant).
- Supin : 1 _partītum_, partager (pour partager) ; 2 _partītū_, à partager.

Adjectif verbal : _partiendus (-a, -um)_, qui doit être partagé (qu’on doit partager).

On conjugue sur _partior_ les verbes suivants :

- _adorīrī_ (_adorior_, _adortus sum_), trans., attaquer à l’improviste ;
- _blandīrī_ (_blandior_, _blanditus sum_), intrans., caresser, flatter.

#sect(265) Contrairement à ce qui a lieu pour le passif (§ 246, Rem.), on trouve assez souvent des deuxièmes personnes du singulier de l’indicatif présent en _-re_.

- Ex. : _Imitare_, tu imites, au lieu de _imitaris_.
- _Partire_, tu partages, au lieu de _partiris_, etc.

#sect(266) *_Multi eum imitantur._* — Certains verbes passifs français, comme _être imité_, _être suivi_, etc., n’ont pas d’équivalent littéral en latin, parce que les verbes qui signifient _imiter_, _suivre_, etc., sont des verbes déponents.

Dans les phrases où ces verbes se rencontrent, il faut tourner le passif par l’actif.

- Ex. : Il est imité par beaucoup de gens (tournez : beaucoup de gens l’imitent), _multi eum imitantur_.

Mais l’on pourra dire :

« Il doit être imité, » _imitandus est_ (§ 259), parce que _imitor_ étant transitif, possède un adjectif verbal de sens passif.

#sect(267) *Verbes tantôt déponents, tantôt actifs.* — Quelques verbes se rencontrent tantôt avec la forme déponente, tantôt avec la forme active.

- Ex. : _ludifico_ et _ludificor_, se jouer ou se moquer de ; _luxurio_ et _luxurior_, être exubérant ; etc.

#remarque[I°. _Mériter_ se dit _mereor_, rarement _mereo_ ; mais au parfait, on emploie aussi bien _merui_ que _meritus sum_.

II°. _Assentior_, je donne mon assentiment, fait au parfait _assensus sum_, mais quelquefois aussi _assensi_.]

#sect(268) *Verbes semi-déponents.* — Quelques verbes présentent dans leur conjugaison un mélange de formes déponentes et de formes actives. On les appelle _semi-déponents_.

1° Le verbe _revertor_, revenir sur ses pas, suit la conjugaison active au _parfait_ et aux temps qui en dérivent :

- _reverti_, je suis revenu sur mes pas ;
- _reverteram_, j’étais revenu sur mes pas, etc.

Mais le même verbe a un participe passé de forme déponente, qui est _reversus_, étant revenu sur ses pas.

2° Les verbes _audeo_, j’ose, _gaudeo_, je me réjouis, _soleo_, j’ai coutume, et _fido_, je me fie, ont un participe passé de forme déponente qui a le sens actif. Ils forment leur parfait (et les temps qui en dérivent) de ce participe passé, joint aux différents temps du verbe _sum_ :

- _Audeo_, _ausus sum_, j’ai osé ; _audēre_, oser. — _ausus eram_, j’avais osé, etc.
- _Gaudeo_, _gavisus sum_, je me suis réjoui ; _gaudēre_, se réjouir. — _gavisus eram_, je m’étais réjoui, etc.
- _Sōleo_, _solitus sum_, j’ai eu coutume ; _solēre_, avoir coutume. — _solitus eram_, j’avais eu coutume, etc.
- _Fīdo_, _fisus sum_, je me suis fié ; _fidēre_, se fier. — _fisus eram_, je m’étais fié, etc.

#remarque[I°. Un certain nombre de verbes qui ne sont pas semi-déponents ont néanmoins des participes passés à sens actif. Tels sont :

#table(
  columns: (auto, 1fr, auto, 1fr),
  [_Adolescĕre_], [grandir], [_adultus_], [devenu grand, adulte],
  [_Assuescĕre_], [s’habituer], [_assuetus_], [ayant pris l’habitude, habitué],
  [_Cenāre_], [dîner], [_cenatus_], [ayant dîné],
  [_Conjurāre_], [conjurer, conspirer], [_conjuratus_], [ayant conspiré],
  [_Jurāre_], [prêter serment], [_juratus_], [ayant prêté serment],
  [_Obsolescĕre_], [vieillir], [_obsolētus_], [vieilli, passé de mode],
  [_Potāre_], [boire], [_potus_], [ayant bu],
  [_Prandĕre_], [déjeuner], [_pransus_], [ayant déjeuné],
)

On trouve de même _conspiratus_, ayant conspiré :

- Ex. : _Conspiratis factionum partibus_, les partis politiques ayant conspiré (PHÈDRE, _Fables_, 1, 2, 4).

II°. Quelques-uns de ces participes ont à la fois le sens actif et le sens passif. Ainsi _potus_ signifie non seulement « qui a bu », mais aussi « qui a été bu ». _Juratus_ signifie « ayant prêté serment » et aussi « qui a été juré ».]

#sect(269) *Participes passés déponents à sens passif.* — On a vu (§ 257) que le participe passé des verbes déponents a le sens actif. Contrairement à cette règle, un certain nombre de verbes déponents ont un participe passé qui peut avoir le sens passif.

Ex. :

- _comitātus_, qui a accompagné ou qui a été accompagné ;
- _confessus_, qui a avoué ou qui a été avoué ;
- _depopulatus_, qui a ravagé ou qui a été ravagé ;
- _meditatus_, qui a médité ou qui a été médité ;
- _opinatus_, qui a conjecturé ou qui a été conjecturé ;
- _pactus_, qui a conclu ou qui a été conclu ;
- _partitus_, qui a partagé ou qui a été partagé ;
- _testatus_, qui a attesté ou qui a été attesté.

== IRRÉGULARITÉS DANS LA FORMATION DES TEMPS

#sect(270) Comme à la voix active, il y a, à la voix déponente, un certain nombre de verbes qui forment les temps du passé d’une façon irrégulière.

Voici les principaux#footnote[On a suivi les mêmes principes que pour les verbes actifs. Voy. p. 131, note 1. — On a indiqué les participes futurs toutes les fois qu’ils ont une formation différente de celle du participe passé.] :

=== DEUXIÈME CONJUGAISON

*Parfait*

- _fateor_, avouer, _fassus sum_, j’ai avoué.
- _confiteor_, avouer, _confessus sum_, j’ai avoué.
- _medeor_, soigner, guérir, inusité et remplacé par _sanavi_, j’ai guéri.
- _reor_, être d’avis, _ratus sum_, j’ai été d’avis.
- _tueor_, veiller sur, protéger, inusité et remplacé par _tutatus sum_, j’ai protégé.
- _intueor_, regarder, observer, inusité et remplacé par _aspexi_, j’ai regardé.

=== TROISIÈME CONJUGAISON

*Parfait*

- _apiscor_, à peu près inusité.
- _adipiscor_, obtenir, _adeptus sum_, j’ai obtenu.
- _expergiscor_, se réveiller, _experrectus sum_, je me suis réveillé.
- _fruor_, jouir de, parfait inusité (part. futur _fruiturus_).
- _perfruor_, jouir pleinement de, _perfructus sum_, j’ai joui pleinement de.
- _fungor_, s’acquitter de, _functus sum_, je me suis acquitté de.
- _gradior_, marcher, parfait inusité.
- _aggredior_, marcher vers, _aggressus sum_, j’ai marché vers.
- _egredior_, sortir, _egressus sum_, je suis sorti.
- _ingredior_, entrer, _ingressus sum_, je suis entré.
- _progredior_, s’avancer, _progressus sum_, je me suis avancé.
- etc.
- _labor_, glisser, _lapsus sum_, j’ai glissé.
- _collabor_, s’affaisser, _collapsus sum_, je me suis affaissé.
- _dilabor_, se dissiper, _dilapsus sum_, je me suis dissipé.
- _elabor_, s’échapper, _elapsus sum_, je me suis échappé.
- etc.
- _irascor_, s’irriter, parfait inusité.

(L’ancien participe _iratus_ n’est plus qu’un adjectif.)

- _loquor_, parler, _locutus sum_, j’ai parlé.
- _morior_, mourir, _mortuus sum_, je suis mort (part. futur _moriturus_).
- _nanciscor_, rencontrer par hasard, _nanctus_ ou _nactus sum_, j’ai rencontré par hasard.
- _nascor_, naître, _natus sum_, je suis né (pas de participe futur).
- _nitor_, s’appuyer sur, s’efforcer, _nixus sum_#footnote[La forme _nisus sum_ est plus rare et s’emploie surtout quand le verbe signifie s’efforcer de.], je me suis appuyé sur.
- _obliviscor_, oublier, _oblitus sum_, j’ai oublié#footnote[Ne pas confondre _oblitus_ avec _oblītus_ (p. 144, note 3).].
- _paciscor_, stipuler, _pactus sum_ ou _pepigi_, j’ai stipulé.
- _pascor_, paître, _pastus sum_, je me suis repu.
- _patior_, souffrir, _passus sum_, j’ai souffert.

(_plector_, inusité),

- _amplector_, embrasser, _amplexus sum_, j’ai embrassé.
- _complector_, étreindre, _complexus sum_, j’ai étreint.
- _proficiscor_, partir, _profectus sum_, je suis parti.
- _ulciscor_, venger, punir, _ultus sum_, j’ai vengé.
- _utor_, se servir, _usus sum_, je me suis servi.
- _vescor_, se nourrir, parfait inusité.

=== QUATRIÈME CONJUGAISON

*Parfait*

- _orior_, se lever, _ortus sum_, je me suis levé (part. fut. _oriturus_).
- _ordior_, commencer, _orsus sum_, j’ai commencé.
- _metior_, mesurer, _mensus sum_, j’ai mesuré.
- (_perior_, inusité)
- _experior_, essayer, _expertus sum_, j’ai essayé.

#remarque[I. Les formes suivantes de _orior_ appartiennent à la troisième conjugaison :

- _Indic. prés._ : _orĕris_, _orĭtur_, _orĭmur_, _orĭmini_.
- _Impérat._ : _orĕre_, _orĭmini_.

L’_imparfait du subjonctif_ suit tantôt la 3#super[e] et tantôt la 4#super[e] conjugaison : on trouve _orĕrer_ et _orĭrer_.

Il en est de même dans tous les composés de _orior_, sauf _adorior_, j’attaque, qui suit régulièrement la 4#super[e] conjugaison.

II. Pour _assentior_, _assensus sum_ (voy. § 267, Rem. II).]

== VERBES IRRÉGULIERS

#sect(271) Un certain nombre de verbes sont tout à fait irréguliers. Tels sont :

- _ferre_, porter ;
- _edere_, manger ;
- _velle_, vouloir ;
- _nolle_, ne pas vouloir ;
- _malle_, aimer mieux ;
- _ire_, aller ;
- _fieri_, être fait ou devenir.

#sect(272) *Conjugaison de _féro_, je porte. — Voix active.*

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  [*Présent*],
  [Je porte \ *S.* 1 _féro_ \ 2 _fers_ \ 3 _fert_ \ *P.* 1 _férimus_ \ 2 _fertis_ \ 3 _férunt_],
  [Que je porte ou je porterais \ 1 _féram_ \ 2 _ferās_, etc.],
  [*Imparfait*],
  [Je portais \ 1 _férēbam_ \ 2 _férēbās_, etc.],
  [Que je portasse ou je porterais \ 1 *_ferrem_* \ 2 _ferres_, etc.],
  [*Futur*],
  [Je porterai \ 1 _féram_ \ 2 _ferēs_, etc.],
  [],
  [*Parfait ou passé*],
  [Je portai, j’ai porté ou j’eus porté \ 1 _tŭli_ \ 2 _tulisti_, etc.],
  [Que j’aie porté \ 1 _tŭlĕrim_ \ 2 _tŭlĕris_, etc.],
  [*Plus-que-parfait*],
  [J’avais porté \ 1 _tŭlĕram_ \ 2 _tŭlĕrās_, etc.],
  [Que j’eusse porté ou j’aurais porté \ 1 _tulissem_ \ 2 _tulisses_, etc.],
  [*Futur antérieur*],
  [J’aurai porté \ 1 _tŭlĕrō_ \ 2 _tŭlĕris_, etc.],
  [],
)

#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Porte (maintenant)* \ 2 *_fer_* \ 2 *_fertĕ_*],
  [*Porter* \ *_ferrĕ_*],
  [*Portant* \ *_ferens_, _entis_*],
  [*Porte (plus tard)* \ 2 *_fer_* ou *_fertō_* \ 2 *_ferte_* ou *_fertōtĕ_*],
  [*Devoir porter* \ *_lātūrum_* (-am, -um) _esse_],
  [*Destiné ou disposé à porter, devant porter* \ *_lātūrus_* (-a, -um)],
  [],
  [*Avoir porté* \ *_tulisse_*],
  [],
)

Le _gérondif_ et le _supin_ ont les formes suivantes :

*Gérondif :*

- Acc. (ad) _ferendum_ (pour) porter ;
- Gén. _ferendi_ de porter ;
- Dat. _ferendō_ à porter ;
- Abl. _ferendō_ par le fait de porter (en portant).

*Supin :*

- *1.* _lātum_, porter (pour porter) ;
- *2.* _lātū_, à porter.

#remarque[I. En somme, les seules formes irrégulières sont celles qui sont imprimées en caractères gras.

II. Le passif se forme de l’actif, suivant la règle donnée p. 106. Voy. à la page suivante.]

#sect(273) *Conjugaison de _fĕrŏr_, je suis porté, on me porte. — Voix passive.*

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  [*Présent*],
  [Je suis porté (ou me porte) \ *S.* 1 _fĕrŏr_ \ 2 *_ferris_* \ 3 *_fertŭr_* \ *P.* 1 _fĕrĭmŭr_ \ 2 _fĕrĭmĭnī_ \ 3 _fĕruntŭr_],
  [Que je sois porté (qu’on me porte) \ 1 _ferăr_ \ 2 _ferāris_ ou _ferāre_, etc.],
  [*Imparfait*],
  [J’étais porté (on me portait) \ 1 _ferēbăr_ \ 2 _ferēbārīs_ ou _ferēbārĕ_, etc.],
  [Que je fusse porté (qu’on me portât) \ 1 *_ferrĕr_* \ 2 _ferrēris_ ou _ferrēre_, etc.],
  [*Futur*],
  [Je serai porté (on me portera) \ 1 _ferăr_ \ 2 _ferērīs_ ou _ferērĕ_, etc.],
  [],
  [*Parfait ou passé*],
  [Je fus porté (on me porta) \ 1 _lātus_ (-ă, -um) _sum_ \ 2 _lātus_ — _es_, etc.],
  [Que j’aie été porté (qu’on m’ait porté) \ 1 _lātus_ (-ă, -um) _sim_ \ 2 _lātus_ — _sis_, etc.],
  [*Plus-que-parfait*],
  [J’avais été porté (on m’avait porté) \ 1 _lātus_ (-ă, -um) _ĕram_ \ 2 _lātus_ — _ĕras_, etc.],
  [Que j’eusse été porté (qu’on m’eût porté) \ 1 _lātus_ (-ă, -um) _essem_ \ 2 _lātus_ — _essēs_, etc.],
  [*Futur antérieur*],
  [J’aurai été porté (on m’aura porté) \ 1 _lātus_ (-ă, -um) _ĕrō_ \ 2 _lātus_ — _ĕris_, etc.],
  [],
)

#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Sois porté (maintenant)* \ 2 (*_ferrĕ_*) \ 2 (_fĕrĭmĭnī_)],
  [*Être porté* \ *_ferrī_*],
  [],
  [*Sois porté (plus tard)* \ 2 (*_ferrō_*) \ 2 (_fĕrĭmĭnī_)],
  [*Devoir être porté* \ _lātum_ (invariable) _īrī_],
  [],
  [],
  [*Avoir été porté* \ _lātum_ (-am, -um) _esse_],
  [*Porté, ayant été porté* \ _lātus_ (-ă, -um)],
)

*Adjectif verbal :* _Férendus_ (-a, -um), qui doit être porté (qu’on doit porter).

#remarque[Parmi les composés, _rĕfĕro_, rapporter, fait au parfait _rettuli_ (mieux que _retuli_) ; au supin, _relātum_. L’impersonnel _rĕfert_, il importe, fait au parfait _rettulit_.]

#sect(274) *Conjugaison de _ĕdo_, je mange.*

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  [*Présent*],
  [Je mange \ *S.* 1 _ĕdo_ \ 2 _ĕdis_ ou *_ēs_* \ 3 _ĕdit_ ou *_est_* \ *P.* 1 _ĕdimus_ \ 2 _ĕditis_ ou *_estis_* \ 3 _ĕdunt_],
  [Que je mange ou je mangerais \ 1 _ĕdam_ \ 2 _ĕdās_, etc.],
  [*Imparfait*],
  [Je mangeais \ 1 _ĕdēbam_ \ 2 _ĕdēbās_, etc.],
  [Que je mangeasse ou je mangerais \ 1 _ĕderem_ ou *_essem_* \ 2 _ĕderēs_ ou *_essēs_*, etc.],
  [*Futur*],
  [Je mangerai \ 1 _ĕdam_ \ 2 _ĕdēs_],
  [],
  [*Parfait ou passé*],
  [Je mangeai ou j’ai mangé \ 1 _ĕdi_, etc.],
  [Que j’aie mangé \ _ĕderim_, etc.],
  [*Plus-que-parfait*],
  [J’avais mangé \ 1 _ĕderam_, etc.],
  [Que j’eusse mangé ou j’aurais mangé \ 1 _ĕdissem_, etc.],
  [*Futur antérieur*],
  [J’aurai mangé \ 1 _ĕdero_, etc.],
  [],
)

#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Mange (maintenant)* \ 2 _ĕde_ ou *_ēs_* \ 2 _ĕdĭtĕ_ ou *_estĕ_*],
  [*Manger* \ _ĕdĕre_ ou *_esse_*],
  [*Mangeant* \ _ĕdens_, _entis_],
  [*Mange (plus tard)* \ 2 _ĕde_ ou *_ēs_*, _ĕdito_ ou *_esto_* \ 2 _ĕdite_ ou *_este_*, _ĕditōte_ ou *_estōte_*],
  [*Devoir manger* \ _ēsurum_ (-am, -um) _esse_],
  [*Destiné ou disposé à manger, devant manger* \ _ēsurus_ (-a, -um)],
  [],
  [*Avoir mangé* \ _ĕdisse_],
  [],
)

Le _gérondif_ et le _supin_ sont réguliers.

#remarque[I. On voit que _edere_ peut se conjuguer régulièrement sur _legere_, mais qu’il peut aussi avoir certaines formes semblables à celles du verbe _esse_, être. On devra éviter les confusions de sens.

II. Sur _edere_ se conjugue le composé _comedere_, manger, dévorer.

- Ex. : Indic. prés. : _comedit_ ou _comest_, il dévore.
- Imparf. subj. : _comederem_ ou _comessem_, je dévorerais.
- Infin. : _comedere_ ou _comesse_, dévorer, etc.]

#sect(275) *Conjugaison synoptique de _vŏlo_, je veux ; — _nōlo_, je ne veux pas ; — _mālo_, je préfère, j’aime mieux.*

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif* (_vŏlo_, _nōlo_, _mālo_)], [*Subjonctif* (_vĕlim_, _nōlim_, _mālim_)]),
  [*Présent*],
  [Je veux, etc. \ *S.* 1 _vŏlo_, _nōlo_, _mālo_ \ 2 _vīs_, _non vīs_, _māvīs_ \ 3 _vult_, _non vult_, _māvult_ \ *P.* 1 _vŏlŭmŭs_, _nōlŭmŭs_, _mālŭmŭs_ \ 2 _vultis_, _non vultis_, _māvultis_ \ 3 _vŏlunt_, _nōlunt_, _mālunt_],
  [Que je veuille, etc. \ 1 _vĕlim_, _nōlim_, _mālim_ \ 2 _vĕlīs_, _nōlīs_, _mālīs_, etc.],
  [*Imparfait*],
  [Je voulais, etc. \ 1 _vŏlēbam_, _nōlēbam_, _mālēbam_ \ 2 _volebās_, _nolebās_, _malebās_, etc.],
  [Que je voulusse ou je voudrais, etc. \ 1 _vellem_, _nollem_, _mallem_ \ 2 _vellēs_, _nollēs_, _mallēs_, etc.],
  [*Futur*],
  [Je voudrai, etc. \ 1 _vŏlam_, _nōlam_, _mālam_ \ 2 _vŏles_, _noles_, _males_, etc.],
  [],
  [*Parfait ou passé*],
  [Je voulus ou j’ai voulu, etc. \ 1 _vŏlŭi_, _nōlŭi_, _mālŭi_ \ 2 _voluisti_, _noluisti_, _maluisti_, etc.],
  [Que j’aie voulu, etc. \ 1 _vŏlŭĕrim_, _nōlŭĕrim_, _mālŭĕrim_ \ 2 _voluĕris_, _nolueris_, _malueris_, etc.],
  [*Plus-que-parfait*],
  [J’avais voulu, etc. \ 1 _vŏlueram_, _nōlueram_, _mālueram_ \ 2 _volueras_, _nolueras_, _malueras_, etc.],
  [Que j’eusse voulu ou j’aurais voulu, etc. \ 1 _vŏlŭissem_, _nōlŭissem_, _mālŭissem_ \ 2 _voluisses_, _noluisses_, _maluisses_, etc.],
  [*Futur antérieur*],
  [J’aurai voulu, etc. \ 1 _vŏlŭĕro_, _nōlŭĕro_, _mālŭĕro_ \ 2 _volueris_, _nolueris_, _malueris_, etc.],
  [],
)

_Nōlo_, je ne veux pas ; — _mālo_, je préfère, j’aime mieux.

#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [*Ne veuille pas (maintenant)* \ 2 _nōlī_ \ 2 _nōlītĕ_],
  [*Vouloir, etc.* \ _vellĕ_, _nollĕ_, _mallĕ_],
  [*Ces trois verbes n’ont pas de participe.*],
  [*Ne veuille pas (plus tard)* \ 2 _nolī_ ou _nōlītō_ \ 2 _nolīte_ ou _nōlītōtĕ_],
  [*Pas d’infinitif futur.*],
  [],
  [],
  [*Avoir voulu, etc.* \ _vōlŭisse_, _nōlŭisse_, _mālŭisse_],
  [],
)

#remarque[I. _Volo_ et _malo_ n’ont pas d’impératif.

II. _Volo_, _nolo_, _malo_ n’ont ni gérondif, ni supin.

III. On trouve quelquefois, surtout dans la langue familière, les expressions _velim_, _nolim_ ou, selon les cas, _velis_, _nolis_, etc., au sens de bon gré, malgré (que je le veuille ou que je ne le veuille pas, etc.).]

#sect(276) *Conjugaison du verbe _eo_, je vais.*

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  [*Présent*], [_Je vais._ \ S. 1 _eo_ \ 2 _is_ \ 3 _it_ \ P. 1 _imus_ \ 2 _itis_ \ 3 _eunt_], [_Que j’aille ou j’irais._ \ _eam_ \ _eas_, etc.],
  [*Imparfait*], [_J’allais._ \ S. 1 _ībam_ \ 2 _ibas_, etc.], [_Que j’allasse ou j’irais._ \ _īrem_ \ _īrēs_, etc.],
  [*Futur*], [_J’irai._ \ S. 1 _ībo_ \ 2 _ibis_, etc.], [],
  [*Parfait ou passé*], [_J’allai, je suis allé, je fus allé._ \ S. 1 _iī_ \ 2 _istī_ \ 3 _iit_ \ P. 1 _iimus_ \ 2 _istis_ \ 3 _ierunt_ ou _ierē_], [_Que je sois allé._ \ _ierim_ \ _ieris_, etc.],
  [*Plus-que-parfait*], [_J’étais allé._ \ S. 1 _ieram_ \ 2 _ieras_, etc.], [_Que je fusse allé ou je serais allé._ \ _issem_ \ _issēs_, etc.],
  [*Futur antérieur*], [_Je serai allé._ \ S. 1 _iero_ \ 2 _ieris_], [],
)

#table(
  columns: (auto, 1fr),
  table.header([], [*Gérondif et supin*]),
  [Acc. (_ad_)], [_eundum_ (pour aller)],
  [Gén.], [_eundi_ (d’aller, etc.)],
  [Supin 1], [_itum_ (aller, pour aller)],
  [Supin 2], [_itu_ (à aller)],
)

#remarque[I. Dans la conjugaison de _eo_, _i_ se change en _e_ devant _a_, _o_, _u_.

II. Certains composés du verbe _eo_ sont transitifs et s’emploient par conséquent au passif#footnote[Au contraire, le verbe simple _eo_ ne se rencontre qu’au passif impersonnel (§ 253) : _itur_, on va ; _itum est_, on alla, etc.].]

*Verbe _eo_, je vais.*

#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [_Va_ (maintenant) \ S. 2 _ī_ \ P. 2 _ītĕ_], [_Aller_ \ _īre_], [_Allant_ \ _iens_, gén. _euntis_],
  [_Va_ (plus tard) \ S. 2 _i_ ou _ītō_ \ P. 2 _ite_ ou _ītōte_], [_Devoir aller_ \ _ītūrum_ (-am, -um) _esse_], [_Disposé à aller, devant aller_ \ _ītūrus_ (-ă, -um)],
  [], [_Être allé_ \ _issĕ_], [],
)

Ex. : _Adeo_, j’aborde (quelqu’un) : passif : _adeor_, on m’aborde, _aditus sum_, on m’a abordé, _adiri_, être abordé.

Les temps du passif se forment des temps de l’actif suivant les règles données p. 166.

#remarque[III. Parmi les composés de _eo_, on remarquera _pereo_, je suis perdu, qui remplace le passif inusité de _perdo_, et _veneo_, je suis vendu, qui remplace le passif inusité de _vendo_. Cf. p. 145, note 2, et 147 note 2.]

#remarque[IV. Sur _eo_ se conjuguent _queo_, je peux, et _nequeo_, je ne peux pas, parf. _quivi_, j’ai pu ; _nequivi_, je n’ai pas pu.

Pas d’impératif ; pas de gérondif ; pas de participe présent ni de participe futur.

_Queo_ se rencontre surtout avec une négation.

Ex. : _Non queo_, je ne peux pas.

D’ailleurs, ni _queo_ ni _nequeo_ ne sont bien employés.]

#sect(277) *Conjugaison du verbe _fio_, je suis.*

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  [*Présent*], [_Je suis fait ou on me fait._ \ S. 1 _fīo_ \ 2 _fīs_ \ 3 _fit_ \ P. 1 _fīmus_ \ 2 _fītis_ \ 3 _fīunt_], [_Que je sois fait ou qu’on me fasse._ \ _fiam_ \ _fiās_, etc.],
  [*Imparfait*], [_J’étais fait ou on me faisait._ \ S. 1 _fiēbam_ \ 2 _fiēbās_, etc.], [_Que je fusse fait ou qu’on me fît._ \ _fierem_ \ _fierēs_, etc.],
  [*Futur*], [_Je serai fait ou on me fera._ \ S. 1 _fiam_ \ 2 _fiēs_, etc.], [],
  [*Parfait ou passé*], [_J’ai été fait ou on m’a fait._ \ S. 1 _factus sum_ \ 2 — _ēs_, etc.], [_Que j’aie été fait ou que l’on m’ait fait._ \ _factus sim_ \ — _sīs_, etc.],
  [*Plus-que-parfait*], [_J’avais été fait ou on m’avait fait._ \ S. 1 _factus eram_ \ 2 — _erās_, etc.], [_Que j’eusse été fait ou que l’on m’eût fait._ \ _factus essem_ \ — _essēs_, etc.],
  [*Futur antérieur*], [_J’aurai été fait ou on m’aura fait._ \ S. 1 _factus erō_ \ 2 — _eris_, etc.], [],
)

*_Fait_, passif de _facio_, je fais.*

#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [Pas d’impératif.], [_Être fait_ \ _fiĕri_ \ _Devoir être fait_ \ _factum_ (invariable) _īrī_], [],
  [], [_Avoir été fait_ \ _factum_ (-am, -um) _esse_], [_Fait, ayant été fait_ \ _factus_ (-ă, -um)],
)

*Adjectif verbal.* _Faciendus_ (_a_, _um_), qui doit être fait, qu’on doit faire.

#remarque[I. Les verbes composés de _facio_ sont, les uns en _facio_, les autres en _ficio_. Ceux en _facio_ forment leur passif comme le verbe simple. Ex. : _calefacio_, j’échauffe ; passif _calefio_, je suis échauffé (on m’échauffe). Le parfait est _calefactus sum_.

Au contraire, ceux qui sont en _ficio_ ont un passif _régulier_. Ex. : _conficio_, j’achève ; passif _conficior_, je suis achevé (on m’achève). Le parfait est _confectus sum_ (voy. § 339, 2°).

II. _Fio_ veut dire aussi : 1° devenir ; 2° arriver. Quand il signifie _arriver_, l’infinitif futur est _fore_ ou _futurum esse_.]

== VERBES DÉFECTIFS

#sect(278) On entend par _verbes défectifs_ ceux qui ne sont pas usités à tous les temps ou à toutes les personnes.

#sect(279) Les verbes _memini_, je me souviens, _odi_, je hais, _cœpi_, j’ai commencé, ne sont usités qu’au _parfait_ et aux temps qui en sont formés.

#sect("280 bis") *Conjugaison synoptique de*

#table(
  columns: (auto, 1fr, 1fr, 1fr, 1fr),
  table.header([], [_Je me souviens_], [_Je hais_], [_Que je me souvienne_ \ _Je me souviendrais_], [_Que je haïsse_ \ _Je haïrais_]),
  [*Parfait*], [], [], [], [],
  [S. 1], [_memini_], [_ōdi_], [_meminerim_], [_ōderim_],
  [S. 2], [_memīnisti_], [_ōdisti_], [_meminēris_], [_ōderis_],
  [S. 3], [_meminit_], [_ōdit_], [_meminerit_], [_ōderit_],
  [P. 1], [_meminimus_], [_ōdimus_], [_meminerimus_], [_ōderimus_],
  [P. 2], [_meministis_], [_ōdistis_], [_meminerītis_], [_ōderitis_],
  [P. 3], [_meminērunt_], [_ōdērunt_], [_meminerint_], [_ōderint_],
  [*Plus-que-parfait*], [_Je me souvenais_], [_Je haïssais_], [_Que je me souvinsse_ \ _Je me souviendrais_], [_Que je haïsse_ \ _Je haïrais_],
  [S. 1], [_meminĕram_], [_ōderam_], [_meminissem_], [_ōdissem_],
  [S. 2], [_meminĕrās_], [_ōderās_], [_meminisses_], [_ōdisses_],
  [S. 3], [_meminĕrat_], [_ōderat_], [_meminisset_], [_ōdisset_],
  [P. 1], [_meminĕrāmus_], [_ōderāmus_], [_meminissemus_], [_ōdissemus_],
  [P. 2], [_meminĕrātis_], [_ōderātis_], [_meminissetis_], [_ōdissetis_],
  [P. 3], [_meminĕrant_], [_ōderant_], [_meminissent_], [_ōdissent_],
  [*Futur antérieur*], [_Je me souviendrai_], [_Je haïrai_], [], [],
  [S. 1], [_meminero_], [_ōdero_], [], [],
  [S. 2], [_meminĕris_], [_ōderis_], [], [],
  [S. 3], [_meminerit_], [_ōderit_], [], [],
  [P. 1], [_meminerimus_], [_ōderimus_], [], [],
  [P. 2], [_meminĕritis_], [_ōderitis_], [], [],
  [P. 3], [_meminerint_], [_ōderint_], [], [],
)

#sect(280) _Memini_ et _odi_ sont des parfaits qui ont le sens du présent. Le parfait _cœpi_ a bien le sens du parfait, mais le présent et les temps formés du présent n’existent pas.

#remarque[Il ne faut pas confondre _cœpi_ avec _incepi_, parf. de _incipio_, je commence. _Incipio_ est un composé très régulier de _capio_ (_incepi_, _inceptum_, _incipĕre_).]

*_Memini_, je me souviens, et _ōdi_, je hais.*

#table(
  columns: (auto, 1fr, 1fr, 1fr),
  table.header([], [*Impératif*], [*Infinitif*], [*Participe*]),
  [S.], [_Souviens-toi_ \ 2 _mĕmentō_ \ _Odi_ n’a pas d’impératif], [_Se souvenir_ \ _mĕminisse_ \ _Haïr_ \ _ōdisse_], [Pas de participe],
  [P.], [2 _mĕmentōte_], [], [],
)

#sect(281) *Conjugaison de _cœpi_, je commençai, j’ai commencé ou j’eus commencé.*

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Indicatif*], [*Subjonctif*]),
  [*Parfait*], [_Je commençai, j’ai commencé ou j’eus commencé._ \ S. 1 _cœpi_ \ 2 _cœpisti_ \ 3 _cœpit_ \ P. 1 _cœpimus_ \ 2 _cœpistis_ \ 3 _cœpērunt_], [_Que j’aie commencé._ \ _cœperim_ \ _cœperis_ \ _cœperit_ \ _cœperimus_ \ _cœperitis_ \ _cœperint_],
  [*Plus-que-parfait*], [_J’avais commencé._ \ S. 1 _cœperam_ \ 2 _cœperas_ \ 3 _cœperat_ \ P. 1 _cœperamus_ \ 2 _cœperatis_ \ 3 _cœperant_], [_Que j’eusse commencé._ \ _cœpissem_ \ _cœpisses_ \ _cœpisset_ \ _cœpissemus_ \ _cœpissetis_ \ _cœpissent_],
  [*Futur antérieur*], [_J’aurai commencé._ \ S. 1 _cœpero_ \ 2 _cœperis_ \ 3 _cœperit_ \ P. 1 _cœperimus_ \ 2 _cœperitis_ \ 3 _cœperint_], [],
)

#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Impératif*], [*Infinitif*], [*Participe*]),
  [], [_Avoir commencé_ \ _cœpisse_], [],
)

#sect(282) *Pons _institui_ _cœptus est_.* — On remarquera la construction suivante :

Le pont _commença_ à être établi, _pons institui cœptus est_ (littér. : le pont fut commencé à être établi).

#regle[Quand le verbe _cœpi_ devrait avoir pour complément un infinitif _passif_, le bon usage veut qu’on remplace _cœpi_ par la forme passive _cœptus sum_ (_cœptus eram_, _ero_, _sim_, _essem_).]

#sect(283) Les verbes _inquam_, _ajo_, _quæso_, _cedo_, _salve_, ne sont usités qu’à _certaines_ formes _isolées_.

On ne trouve guère, pour _inquam_ et pour _ajo_, que les formes suivantes :

#table(
  columns: (auto, 1fr, 1fr),
  table.header([], [*Conjugaison de* _inquam_, dis-je.], [*Conjugaison de* _ajo_, je dis.]),
  [*Présent* S. 1], [_inquam_ (dis-je)], [_ajo_ (je dis)],
  [S. 2], [_inquis_ (dis-tu)], [_ais_ (tu dis)],
  [S. 3], [_inquit_ (dit-il)], [_ait_ (il dit)],
  [P. 1], [»], [»],
  [P. 2], [»], [»],
  [P. 3], [_inquiunt_ (disent-ils)], [_ajunt_ (ils disent)],
  [*Imparfait* S. 1], [»], [_ajebam_ (je disais, etc.)],
  [S. 2], [»], [_ajebas_],
  [S. 3], [_inquiebat_ (disait-il)], [_ajebat_],
  [P. 1], [], [_ajebamus_],
  [P. 2], [], [_ajebatis_],
  [P. 3], [], [_ajebant_],
  [*Futur* S. 1], [»], [],
  [S. 2], [_inquies_ (diras-tu)], [],
  [S. 3], [_inquiet_ (dira-t-il)], [],
  [*Parfait ou passé* S. 1], [»], [»],
  [S. 2], [_inquisti_ (as-tu dit)], [»],
  [S. 3], [_inquit_ (a-t-il dit, dit-il)], [_ait_ (dit-il, a-t-il dit)],
)

#sect(284) *_Inquam_, dis-je.* — _Inquam_ ne s’emploie qu’_intercalé_ dans une phrase où l’on rapporte les paroles de quelqu’un.

Ex. :

- Alors Brutus : « J’admire pour ma part, dit-il… »
- _Tum Brutus_ : « _Miror equidem, inquit_… »

#sect(285) *_Ajo_, je dis.* — Le verbe _ajo_ s’emploie d’abord de la même façon que _inquam_.

Ex. : Ennius fait mes délices, dit quelqu’un, _Ennio delector_ ; _ait quispiam_.

Mais _ajo_ s’emploie aussi dans le sens de « affirmer », au lieu de _dico_.

Ex. : Carnéade affirme tantôt ceci, tantôt cela, _Carneades modo ait hoc, modo illud_.

#sect(286) *Quæso*, je prie. — On ne trouve que _quæso_, je t'en prie, je vous en prie, et _quæsumus_, nous vous en prions, formant une sorte de parenthèse.

Ex. :

- Donne-moi ce livre, je l'en prie, _da mihi, quæso, hunc librum_.

#sect(287) *Cĕdŏ*, donne, dis ; voyons. — Sorte d'impératif, malgré sa forme.

Ex. :

- Donne-le-moi, dit-il, _cedo, inquit illum_. (Phèdre, _Fables_, V, 3, 6.)

#sect(288) *Salvē*, salut, bonjour. — On trouve l'impératif singulier _salvē_, l'impératif pluriel _salvēte_, et l'infinitif _salvēre_.

Ex. :

- _Salve, Cassi_, — bonjour, Cassius (littér. : porte-toi bien, Cassius).
- _Salvete, amici_, — salut, amis (littér. : portez-vous bien, amis).
- _Salvēre te jubeō_ (littér. : je demande que tu te portes bien), je te donne le bonjour.

#sect(289) *Verbes impersonnels.* — Un certain nombre de verbes ne sont usités qu'à la _troisième_ personne du _singulier_ de tous les temps. Tels sont :

1° Ceux qui désignent les phénomènes atmosphériques.

#table(
  columns: 3,
  table.header([*Présent*], [*Traduction*], [*Parfait*]),
  [_tonat_], [il tonne], [_tonuit_],
  [_pluit_], [il pleut], [_pluit_],
  [_lucescit_], [il commence à faire jour], [_luxit_ ; etc.],
)

2° Certains verbes qui signifient il est nécessaire, il est utile, il est permis, etc.

#table(
  columns: 3,
  table.header([*Présent*], [*Traduction*], [*Parfait*]),
  [_rēfert_], [il importe], [_retulit_],
  [_ŏportet_], [il faut], [_oportuit_],
  [_dĕcet_], [il convient], [_decuit_],
  [_lĭbet_], [il plaît (à quelqu'un) (de faire telle ou telle chose)], [_libuit_],
  [_lĭcet_], [il est permis], [_licuit_ ; etc.],
)

3° Enfin les verbes suivants, dont on remarquera la construction particulière :

#table(
  columns: 3,
  table.header([*Présent*], [*Traduction*], [*Parfait*]),
  [_me pænitet_], [je me repens, je suis mécontent], [_me pænituit_],
  [_me piget_], [je suis ennuyé, fâché], [_me piguit_],
  [_me pudet_], [j'ai honte], [_me puditum est_ (mieux que _me puduit_)],
  [_me misēret_], [j'ai pitié], [pas de parfait#footnote[J'ai eu pitié se dit _miseritus sum_, de _misereor_, avoir pitié, qui se conjugue régulièrement sur _polliceor_.]],
  [_me tædet_], [je suis dégoûté, fatigué], [_me pertæsum est_],
)

Ainsi le nom ou le pronom qui, en français, est le sujet se met en latin à l'accusatif : je me repens, _me pænitet_.

#remarque[
  1° Ces verbes signifient proprement :

  - _me pænitet_, le repentir, le mécontentement me pénètre ;
  - _me piget_, le déplaisir, l'ennui me pénètre ;
  - _me pudet_, la honte me pénètre ;
  - _me miseret_, la pitié me pénètre ;
  - _me tædet_, le dégoût, la fatigue me pénètre.

  De là vient qu'ils se construisent avec l'accusatif.

  II°. On dira de même :

  - Je commence à me repentir, _incipit me pænitere_ (littér. : le repentir commence à me pénétrer).
  - J'ai l'habitude de me repentir, _solet me pænitere_ (littér. : le repentir a coutume de me pénétrer) ; etc.

  III°. On dit _pænitendi_, de se repentir, _pænitendo_, à se repentir, _ad pænitendum_, pour se repentir, comme si l'indicatif était _pæniteo_.#footnote[Voy., par exemple, _ad pænitendum_. (Phèdre, V, 5, 3.)] On dit de même _pudendi_, _pudendo_, _ad pudendum_.
]

== LATINISMES ET GALLICISMES

=== IV. — Le verbe

*4° L'actif exprimant, non l'action qu'on fait, mais l'action qu'on fait faire.*

- César fit construire un pont. — _Cæsar pontem fecit._
- Pompée faisait transporter par eau du blé pour son armée. — _Pompejus frumentum exercitui navibus supportabat._ (Cés., B. C., III, 44, 1.)
- Cimon fit enterrer à ses frais un certain nombre de pauvres. — _Cimon complures pauperes mortuos suo sumptu extulit._ (Nép., Cim., 4, 3.)

*2° Le passif servant à rendre l'idée des verbes circonstanciels _se laisser_, _se sentir_, _se voir_.*

- Il ne se laisse pas fléchir. — _Non flectitur._
- Je me sens contraint. — _Cogor._
- Je me sens ému de pitié. — _Moveor misericordia._
- Son successeur Pertinax se vit immolé à la fureur des soldats. — _Ejus successor Pertinax militum furori immolatus est._
- Des cris plaintifs se faisaient entendre. — _Voces miserabiles exaudiebantur._ (Liv., I, 29, 5.)

*3° Moyens de remplacer le passif qui manque à certains verbes et particulièrement aux verbes déponents.*

- On admire beaucoup un orateur abondant et sage. — _Magna est admiratio copiose sapienterque dicentis._ (Cic., Off., II, 14, 48.)
- Je hais les Romains et j'en suis haï. — _Odi odioque sum Romanis._ (Liv., XXXV, 19, 6.)
- Être craint et haï. — _Metui et in odio esse._ (Cic., Phil., I, 14, 38.)
// TODO-OCR p-208: référence « Phil., I, 14, 38 » (le dernier chiffre pourrait être 33) ; vérifier sur l'image.
- On vénère justement tout ce qui est supérieur. — _Habet venerationem justam quidquid excellit._ (Cic., de Nat. deor., I, 17, 45.)
- Choses qu'il est facile de connaître et dont on est obligé de se servir. — _Quæ cognitionem habent facilem, usum necessarium._ (Cic., de orat., III, 10, 38.)
- Être oublié. — _Oblivione obrui_ ou _in oblivionem adduci._
- Être soupçonné. — _In suspicionem vocari._

*4° Participe passé passif remplaçant un adverbe comme _alors_, _ensuite_, etc.*

- La guerre, vous l'avez entreprise à cause de nous, et depuis, il y a treize ans que vous ne cessez de la soutenir avec opiniâtreté. — _Bellum propter nos suscepistis, susceptum quartum decimum annum (§ 424, Rem.) pertinaciter geritis._ (Liv., XXVIII, 39, 3.)
- César offre le combat, et alors, Afranius fait sortir du camp son armée. — _Cæsar facit pugnandi potestatem, potestate facta Afranius copias educit._ (Cés., B. G., I, 41, 3.)
- Vous avez coupé la gorge au père, et puis vous l'avez mis au nombre des proscrits. — _Patrem jugulastis, occisum in proscriptorum numerum rettulistis._ (Cic., p. Rosc. Am., 11, 32.)

*5° Deux verbes latins unis par _et_, _ac_, _que_, remplaçant un verbe et un adverbe.*

- Séparer violemment. — _Divellere ac distrahere._
- Armée complètement battue. — _Fusus fugatusque exercitus._
- Prier instamment. — _Orare atque obsecrare._
- Refuser énergiquement. — _Rejicere et aspernari._
- Veiller avec soin. — _Prospicere et consulere._
- S'unir intimement. — _Se applicare et adjungere._ (Cic., amic., 14, 48.)
- Implorer du secours d'une manière pressante. — _Auxilium implorare et flagitare._ (Cic., p. Rab., 3, 9.)
- Rechercher avec ardeur. — _Appetere atque deposcere._ (Cic., Phil., 3, 13, 33.)
- Désirer de tout son cœur. — _Cupere et optare._ (Cic., Phil., 14, 1, 2.)
- Il défend expressément. — _Interdicit atque imperat._ (Cés., B. G., V, 22, 5.)
// TODO-OCR p-209: référence « in Verr., II, 4, 39, 85 » (chiffres peu nets sur l'image) ; vérifier.
- Profondément troublé. — _Commotus perturbatusque._ (Cic., in Verr., II, 4, 39, 85.)

*6° Un verbe latin remplaçant un adverbe français.*

- J'admire constamment la gravité, la droiture, la sagesse de César. — _Admirari soleo gravitatem et justitiam et sapientiam Cæsaris._ (Cic., ad fam., VI, 6, 10.)
- Ce sont là les cris que font entendre communément les accusateurs. — _Quā vociferatione accusatores uti consuerunt._ (Cic., p. Rosc. Am., 5, 12.)
- César s'éloigne promptement de la ville. — _Cæsar maturat ab urbe proficisci._ (Cés., B. G., I, 7, 1.)
- Je suis résolu à ne plus nourrir mon mal. — _Mihi stat alere morbum desinere._ (Nép., Att., 21, 6.)
- Je vous recommande sans relâche. — _Ego te commendare non desisto._ (Cic., ad fam., VII, 7, 1.)
- Sans doute cela t'ennuiera de recevoir une lettre chaque jour. — _Non dubito quin tibi odiosæ sint epistulæ cotidianæ._ (Cic., ad Att., VIII, 14, 1.)
- Il eut une chance qui peut-être n'arriva à aucun autre. — _Huic uni contigit quod nescio an (§ 447, Rem. III) nulli (s.-e. contigerit)._ (Nép., Tim., 1, 1.)

Les honnêtes gens sont malheureusement trop lents à agir. — _Boni nescio quomodo tardiores sunt._ (Cic., p. Sest., 47, 100.)

Voilà deux points que je ne puis que très difficilement vous accorder. — _Illa duo vereor ut tibi possim concedere._ (Cic., de orat., I, 9, 35.)

*7° Verbes français qu'on ne rend pas en latin ou dont l'idée est exprimée par un mode particulier.*

DEVOIR :

- Je dois avouer. — _Fateor._
- Je dois obéir. — _Pareo._
- Pendant trois ans, Diodore dut rester éloigné de la province et de sa demeure. — _Diodorus triennium provinciā domoque caruit._
- Mais, Albain, tu devais rester fidèle à ta parole. — _At tu dictis Albane, manēres._ (Virg., En., VIII.)
- Tu n'aurais pas dû acheter de blé. — _Frumentum ne emisses_.#footnote[Le subjonctif imparfait et le subjonctif plus-que-parfait expriment ici la nuance marquée en français par le verbe _devoir_.]
- Ils ne savaient pas trop ce qu'ils devaient faire. — _Non satis constabat quid agerent._ (Cés., B. G., III, 14.)
- Décidez si nous devons toujours rester dans les larmes ou nous remettre. — _Statuatis utrum nos semper lugeamus an recreemur._ (Cic., p. Mil., 2.)
- Dois-je parler ou me taire ? — _Eloquar an sileam ?_ (Voy. § 437.)

POUVOIR :

- Je ne puis \[le\] supporter. — _Non fero._
- Souhaitez-le : c'est tout ce que je puis vous dire. — _Illud opta : hoc enim unum dico._
- Ils ne purent soutenir le choc des ennemis. — _Vim hostium non sustinuerunt._ (Nép., Them., 3, 2.)
- Que peut-il faire ? — _Quid faciat ?_ (Voy. § 437.)
- Ils ont pu être cupides, ils ont pu être colères, ils ont pu être obstinés ; mais qu'on les laisse libres de tout soupçon de crime. — _Fuerint cupidi, fuerint irati, fuerint_ (§ 438) _pertinaces ; sceleris vero crimine liceat carere._ (Cic., Tusc., II, 5, 14.)
- Je ne puis vous cacher mon erreur. — _Tibi meum errorem non dissimulaverim._ (Voy. § 235, Rem. II.)

PRÉTENDRE :

- Je ne prétends pas nier. — _Non nego._

SAVOIR :

- Il a su me toucher. — _Me movit._
- Il avait su gagner une telle affection… — _Tantum amorem sibi conciliarat…_ (Cic., p. Arch., 8, 17.)

SAVOIR (synonyme de _pouvoir_) :

- Je ne saurais nier. — _Non negaverim._ (Voy. § 235, Rem. II.) (Voyez ci-dessus au verbe _pouvoir_.)

VOULOIR :

- Je veux oublier. — _Obliviscor._
- Vas-tu hésiter à faire, quand je te le commande, ce que tu voulais faire de toi-même ? — _Num dubitas id me imperante facere quod jam tua sponte faciebas ?_ (Cic., in Cat., I, 5, 13.)
- Si nous voulons parler franchement. — _Si verum dicimus._ (Cic., de Leg., 2, 13.)

*8° Verbes français dont l'idée est rendue en latin par un adverbe ou par une expression analogue.*

// TODO-OCR p-211: renvois « (p. 319) », « (p. 374) », « (p. 379) » peu nets sur l'image ; vérifier.
NE LAISSER PAS DE VENIR (p. 319) : Voy. (p. 374) ; PENSER (p. 379) ; VENIR (p. 379).
