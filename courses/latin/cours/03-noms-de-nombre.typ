#import "/typ/template.typ": *

#show: report.with(
  title: [ Les noms de nombre ],
  course: [ Grammaire latine ],
  university: [ Riemann & Goelzer ],
  reference: [ 03 ],
)

#sect(132) Il y a en latin, comme en français, des noms de nombre _cardinaux_ et des noms de nombre _ordinaux_.

#align(center)[#table(
  columns: 3,
  align: (right, left, left),
  stroke: (x, y) => (top: if y == 0 { 1pt }, bottom: if y == 0 { .5pt }),
  table.header(strong[Notation latine], strong[Noms de nombre cardinaux], strong[Noms de nombre ordinaux]),
  [I], [_ūnŭs_], [_prīmus_],
  [II], [_dŭo_], [_alter_ ou _sēcundus_],
  [III], [_trēs_], [_tertius_],
  [IIII ou IV], [_quattŭor_], [_quartus_],
  [V], [_quinquĕ_], [_quintus_],
  [VI], [_sex_], [_sextus_],
  [VII], [_septem_], [_septĭmus_],
  [VIII], [_octō_], [_octāvus_],
  [VIIII ou IX], [_nŏvem_], [_nōnus_],
  [X], [_dĕcem_], [_dĕcĭmus_],
  [XI], [_undĕcim_], [_undĕcĭmus_],
  [XII], [_dŭōdĕcim_], [_dŭōdĕcĭmus_],
  [XIII], [_trĕdĕcim_], [_tertius decimus_],
  [XIIII ou XIV], [_quattŭordĕcim_], [_quartus decimus_],
  [XV], [_quindĕcim_], [_quintus decimus_],
  [XVI], [_sēdĕcim_], [_sextus decimus_],
  [XVII], [_septendĕcim_], [_septimus decimus_],
  [XVIII], [_dŭōdēvīgintī_], [_dŭōdēvīcēsimus_],
  [XVIIII ou XIX], [_undēvīgintī_], [_undēvīcēsimus_],
  [XX], [_vīgintī_], [_vīcēsimus_],
  [XXI], [_vīgintī unus_], [_vīcēsimus prīmus_],
  [XXII], [_vīgintī duo_], [_vīcēsimus alter_],
  [XXIII], [_vīgintī trēs_, etc.], [_vīcēsimus tertius_, etc.],
  [XXVIII], [_dŭōdētrīgintā_], [_dŭōdētrīcēsimus_],
  [XXVIIII ou XXIX], [_undētrīgintā_], [_undētrīcēsimus_],
  [XXX], [_trīgintā_], [_trīcēsimus_],
  [XXXX ou XL], [_quadrāgintā_], [_quadrāgēsimus_],
  [L], [_quinquāgintā_], [_quinquāgēsimus_],
  [LX], [_sexāgintā_], [_sexāgēsimus_],
  [LXX], [_septŭāgintā_], [_septŭāgēsimus_],
  [LXXX], [_octōgintā_], [_octōgēsimus_],
  [LXXXX ou XC], [_nōnāgintā_], [_nōnāgēsimus_],
  [C], [_centum_], [_centēsimus_],
  [CI], [_centum unus_], [_centēsimus prīmus_],
  [CII], [_centum duo_, etc.], [_centēsimus alter_, etc.],
  [CC], [_dūcentī_], [_dūcentēsimus_],
  [CCC], [_trēcentī_], [_trēcentēsimus_],
  [CCCC ou CD], [_quadringentī_], [_quadringentēsimus_],
  [D ou IↃ], [_quingentī_], [_quingentēsimus_],
  [DC], [_sescentī_], [_sescentēsimus_],
  [DCC], [_septingentī_], [_septingentēsimus_],
  [DCCC], [_octingentī_], [_octingentēsimus_],
  [DCCCC], [_nongentī_], [_nongentēsimus_],
  [M ou CIↃ], [_mille_], [_millēsimus_],
  [MI], [_mille unus_], [_millēsimus prīmus_],
  [MII], [_mille duo_, etc.], [_millēsimus alter_, etc.],
  [MM ou I̅I̅], [_duo mília_ (_millia_)], [_bis millēsimus_],
  [MMM ou I̅I̅I̅], [_tria mília_], [_ter millēsimus_],
  [MMMM ou I̅V̅], [_quattuor mília_, etc.], [_quater millēsimus_, etc.],
  // TODO-OCR p-078: notations des grands nombres (CCIↃↃ, CCCIↃↃↃ, X̅X̅, C̅) peu lisibles sur l'image
  [CCIↃↃ ou X̅], [_dĕcem mília_], [_dĕciēs millēsimus_],
  [CCIↃↃ ou X̅X̅], [_vīgintī mília_, etc.], [_vīciēs millēsimus_, etc.],
  [CCCIↃↃↃ ou C̅], [_centum mília_], [_centiēs millēsimus_],
)]

#remarque[*Remarques.* — I. Le latin, au lieu de dire dix-huit, dit deux (ôtés) de vingt, _duodeviginti_ ; de même 38 se dit _duodequadraginta_ ; 58 se dit _duodesexaginta_, etc. ; 98 se dit _duodecentum_.

Pareillement, au lieu de dire dix-neuf, le latin dit un (ôté) de vingt, _undeviginti_ ; de même 39 se dit _undequadraginta_ ; 59 se dit _undesexaginta_, etc. ; 99 se dit _undecentum_.

II. Au lieu de dire la deux millième année, le latin dit : la deux fois millième année, _bis millesimus annus_ ; de même _ter millesimus_ signifie mot à mot trois fois millième ; _quater millesimus_, quatre fois millième, etc.

III. Au lieu de dire _viginti unus_, _viginti duo_, etc., on peut dire aussi : _unus et viginti_, _duo et viginti_, etc. La règle est donc de n’ajouter _et_ que si c’est le plus petit nombre qui précède#footnote[Toutefois, quand on intercale un mot entre les deux parties d’une expression numérique, comme _octoginta tres_ par exemple, on est bien obligé d’employer _et_ devant _tres_. \ Ex. : Il y avait quatre-vingt-trois vaisseaux, _octoginta erant et tres naves_. \ Environ cent vingt soldats, _centum ferme et viginti milites_.]. — Il en est de même des noms de nombre ordinaux supérieurs à vingt ; on dit : _vicesimus alter_ ou _alter et vicesimus_. Il faut remarquer qu’on dit (si l’on n’ajoute pas _et_) _vicesimus primus_ et (si l’on ajoute _et_) _unus et vicesimus_.]

#sect(133) Les noms de nombre _ordinaux_ se déclinent tous sur _bonus_, _bona_, _bonum_, à l’exception de _alter_, second (§ 197).

#sect(134) Au contraire, les noms de nombre _cardinaux_ sont _presque tous invariables_.

Les _seuls_ noms de nombre cardinaux qui se déclinent sont les suivants :

1° _Unus_, _una_, _unum_, un, une.

#align(center)[#table(
  columns: 4,
  align: (left, center, center, center),
  stroke: (x, y) => (top: if y == 0 { 1pt }, bottom: if y == 0 { .5pt }),
  table.header([], strong[Masculin], strong[Féminin], strong[Neutre]),
  [Nom.], [_ūnus_ (un)], [_ūna_ (une)], [_ūnum_ (un)],
  [Acc.], [_unum_], [_unam_], [_unum_],
  [Gén.], [_unīus_], table.cell(colspan: 2, rowspan: 2)[pour les trois genres],
  [Dat.], [_unī_],
  [Abl.], [_unō_], [_unā_], [_unō_],
)]

#remarque[*Remarque.* — _Unus_ signifie aussi seul, unique. Dans ce sens, il a un vocatif, _une_, _una_, _unum_, et un pluriel, _uni_, _unæ_, _una_, qui se décline sur _boni_, _bonæ_, _bona_.]

2° _Duo_, _duæ_, _duo_, deux.

#paradigme(("", "Masculin", "Féminin", "Neutre"), ("Nom.", "duo", "duae", "duo"), ("Acc.", "duōs ou duo", "duas", "duo"), ("Gén.", "duorum", "duarum", "duorum"), ("Dat.", "duobus", "duabus", "duobus"), ("Abl.", "duobus", "duabus", "duobus"))

#remarque[*Remarques.* — I. Au génitif pluriel, _duum_, au lieu de _duorum_, n’est pas rare.

II. Sur _duo_ se décline _ambo_, _ambæ_, _ambo_, qui signifie les deux ensemble, les deux à la fois.]

- Ex. : Deux soldats, _duo milites_ ; les deux soldats, _ambo milites_.

3° _Trēs_, _tria_, trois.

#paradigme(("", "Masculin et féminin", "Neutre"), ("Nom.", "trēs", "tria"), ("Acc.", "trēs", "tria"), ("Gén.", "trium", "trium"), ("Dat.", "tribus", "tribus"), ("Abl.", "tribus", "tribus"))

4° _Ducenti_, deux cents, etc.

Les noms des _centaines_ (de _ducenti_ à _nongenti_) se déclinent sur _boni_, _bonæ_, _bona_.

- Ex. : _Ducenti_, _ducentæ_, _ducenta_, deux cents ;
- _Trecenti_, _trecentæ_, _trecenta_, trois cents, etc.

#remarque[*Remarque.* — Le génitif pluriel de tous ces _multiples de cent_ est très souvent en _-um_.

Ainsi l’on trouve fréquemment _ducentum_ à côté de _ducentorum_.]

5° _Mille_, mille.

Au singulier, _mille_ est un adjectif indéclinable.

- Ex. : Nom. Acc. _mille homines_ (_homines mille_), mille hommes.
- Gén. _mille hominum_, de mille hommes.
- Dat. Abl. _mille hominibus_, à ou par mille hommes.

Au pluriel, _milia_ (mieux que _millia_) est un substantif neutre de la troisième déclinaison, qui se décline sur _cubilia_ (p. 28).

_Milia_ signifie proprement des milliers. Le français dit : deux mille fantassins ; le latin dit ordinairement : deux milliers de fantassins, _duo milia peditum_ (en mettant le substantif au génitif).

On trouve aussi quelquefois le mot _milia_ en apposition.

- Ex. : Il avait trois mille archers, _sagittarios tria milia habebat_ (m. à m., il avait \[comme\] archers trois milliers).

#sect(135) *Emploi des noms de nombre ordinaux.* — Remarquez les cas suivants, dans lesquels le français emploie le nombre cardinal, tandis que le latin se sert du nombre ordinal.

- Ex. : L’an trois cent cinquante-neuf (_tournez_ : la trois cent cinquante-neuvième année), _annus trecentesimus undesexagesimus_.
- Le livre quatre (le livre quatrième), _liber quartus_.
- Le chapitre trois (le chapitre troisième), _caput tertium_.
- Antiochus III (Antiochus troisième), _Antiochus tertius_.
- Il est huit#footnote[On remarquera que « huit heures » chez les Latins correspond à une heure tout à fait différente chez nous, voy. § 523.] heures (_tournez_ : c’est la huitième heure), _hora octava est_.

== NOMS DE NOMBRE DISTRIBUTIFS

#sect(136) Le latin possède une catégorie spéciale de noms de nombre, que l’on appelle _distributifs_. Ce sont tous des adjectifs du pluriel ; ils se déclinent sur _boni_, _bonæ_, _bona_, à l’exception du génitif, qui est irrégulier.

- Ex. : _bini_, deux par deux ; génitif pluriel masculin ou neutre : ordinairement _binum_ (et non _binorum_) ; génitif féminin : _binum_ ou _binarum_.

Voici la liste des noms de nombre distributifs.

#align(center)[#table(
  columns: (auto, 1fr, auto, 1fr),
  align: (right, left, right, left),
  stroke: none,
  inset: (x: .6em, y: .2em),
  [1], [_singuli_], [40], [_quadragēni_],
  [2], [_bini_], [50], [_quinquāgēni_],
  [3], [_terni_], [60], [_sexāgēni_],
  [4], [_quaterni_], [70], [_septuāgēni_],
  [5], [_quini_], [80], [_octōgēni_],
  [6], [_sēni_], [90], [_nonāgēni_],
  [7], [_septēni_], [100], [_centēni_],
  [8], [_octōni_], [101], [_centēni singuli_],
  [9], [_novēni_], [102], [_centēni bini_, etc.],
  [10], [_dēni_], [200], [_dūcēni_],
  [11], [_undēni_], [300], [_trecēni_],
  [12], [_duodēni_], [400], [_quadringēni_],
  [13], [_terni dēni_], [500], [_quingēni_],
  [14], [_quaterni dēni_], [600], [_sescēni_],
  [15], [_quini dēni_], [700], [_septingēni_],
  [16], [_sēni dēni_], [800], [_octingēni_],
  [17], [_septēni dēni_], [900], [_nongēni_],
  [18], [_octōni dēni_ ou _duodēvicēni_], [1000], [_singula milia_],
  [19], [_novēni dēni_ ou _undēvicēni_], [2000], [_bina milia_],
  [20], [_vicēni_], [3000], [_terna milia_],
  [21], [_vicēni singuli_], [4000], [_quaterna milia_, etc.],
  [22], [_vicēni bini_, etc.], [10000], [_dēna milia_],
  [28], [_duodētricēni_], [20000], [_vicēna milia_, etc.],
  [29], [_undētricēni_], [100000], [_centēna milia_],
  [30], [_trīcēni_], [], [],
)]

#sect(137) *Emploi des distributifs.* — 1° On emploie les noms de nombre distributifs au lieu des noms de nombre cardinaux avec les substantifs qui n’ont pas de singulier.

- Ex. : Deux camps, _bina castra_ ;
- Deux maisons, _binæ ædes_ ;
- J’ai reçu deux lettres, _binas litteras accepi_.

#remarque[*Remarques.* — I. _Duæ ædes_ signifierait deux temples ; _duæ litteræ_, deux lettres de l’alphabet.

II. Avec un substantif qui n’a pas de singulier, un se traduit par _uni_ (et non par _singuli_), trois par _trini_ (et non par _terni_).]

- Ex. : Un camp, _una castra_.
- J’ai reçu trois lettres, _trinas litteras accepi_.

2° On emploie aussi les noms de nombre distributifs dans les multiplications pour exprimer le multiplicande.

- Ex. : Trois fois neuf, _ter noveni_, -æ, -a.

#remarque[
I. « Un million » se dit _decies centena milia_, m. à m. « dix fois cent mille ».

II. Dans une multiplication, « un » se traduit par _singuli_ (et non par _uni_) ; « trois » par _terni_ (et non par _trini_).

- Ex. : Deux fois trois, _bis terni_.
]

3° Enfin on emploie les noms de nombre distributifs dans des phrases semblables à la suivante :

- Ex. : César et Arioviste amenèrent [chacun] dix compagnons, _Cæsar et Ariovistus denos comites adduxerunt_.

_Denos_ signifie : dix chacun ; _decem_ signifierait que César et Arioviste amenèrent « dix compagnons en tout ».

#remarque[
I. Chacun un se traduit par _singuli_ (et non par _uni_) ; chacun trois par _terni_ (et non par _trini_).

- Ex. : Ils amenèrent chacun un compagnon, _singulos comites secum adduxerunt_.
- Ils reçurent chacun trois tuniques, _ternas tunicas acceperunt_.

II. _Singuli_ peut quelquefois se traduire par : l’un après l’autre.

- Ex. : Il (le serpent) se mit à les dévorer (les grenouilles) l’une après l’autre, _corripere cœpit singulas_ (m. à m., une chaque fois).

#align(right)[(Phèdre, _Fables_, I, 2, 25.)]

III. _Bini_ s’emploie sans qu’il y ait aucune idée de répétition pour rendre cette idée : « une paire de ».

- Ex. : _Binos scyphos habebam_, « j’avais une paire de coupes ».

IV. On trouve quelquefois, mais seulement chez les poètes et chez les prosateurs de l’époque impériale, les _distributifs_ employés sans motif, au lieu des _noms de nombre cardinaux_.
]

== ADJECTIFS MULTIPLICATIFS

#sect(138) De certains noms de nombre on forme une double série d’adjectifs en _-plex_, et en _-plus_.

Les adjectifs en _-plex_ suivent régulièrement la troisième déclinaison. On les appelle _multiplicatifs_, et ils servent à exprimer combien de fois se répète la quantité désignée. Ce sont :

- _Simplex_, simple ;
- _Quincuplex_, quintuple ;
- _Duplex_, double ;
- _Septemplex_, septuple ;
- _Triplex_, triple ;
- _Decemplex_, décuple ;
- _Quadruplex_, quadruple ;
- _Centuplex_, centuple.

Les adjectifs en _-plus_ ne s’emploient ordinairement qu’au neutre, comme substantifs, pour indiquer qu’une quantité vaut tant de fois telle autre. Ce sont :

- _Simplus_, qui a une seule fois la valeur de ;
- _Duplus_, deux fois aussi grand ;
- _Triplus_, trois fois aussi grand ;
- _Quadruplus_, quatre fois aussi grand ;
- _Septuplus_, sept fois aussi grand ;
- _Octuplus_, huit fois aussi grand.

#sect(139) En principe, les adjectifs en _-plex_ et les adjectifs en _-plus_ ont un sens tout différent. _Duplex_, par exemple, signifie proprement « qui est composé de deux parties », et _duplus_, « qui est deux fois aussi grand » ; de même pour les autres.

Pour rendre cette idée : « Il entoura le camp d’une double palissade, » on ne pourra donc dire autrement que : _Duplici vallo castra circumdedit_ ; et pour signifier : Il le condamna au double, on devra dire : _Damnavit eum dupli_ (voy. § 387).

#sect(140) Toutefois, les adjectifs en _-plus_ ou en _-plex_ ne sont guère employés que dans certaines formules, et ce sont les adjectifs en _-plex_ qui servent ordinairement, dans la langue courante, pour marquer cette idée qu’_un objet est tant de fois plus grand qu’un autre_.

- Ex. : _Militibus quini viceni denarii dati, duplex centurionibus, triplex equitibus_, on donna aux soldats vingt-cinq deniers (25 fr. 275) par tête, aux centurions le double, le triple aux cavaliers.

L’usage a donc attribué à ces adjectifs un sens qu’ils n’avaient pas à l’origine.

#sect(141) D’ailleurs, l’emploi des mots en _-plus_ ou en _-plex_ n’est pas le seul moyen que la langue latine ait à sa disposition pour exprimer la proportion.

Elle se sert encore d’une double série d’expressions, suivant la nature de l’idée à exprimer.

1° Ainsi l’on peut avoir à dire que telle quantité est une fois, deux fois, trois fois, etc., _aussi grande_ (que telle autre). Dans ce cas, le latin emploie les expressions suivantes :

- _Alterum tantum_, encore une fois autant, deux fois autant ;
- _Ter tantum_, trois fois autant ;
- _Quater tantum_, quatre fois autant, etc.,

expressions qui sont de véritables substantifs.

- Ex. : _Alterum tantum debebat_, il devait deux fois autant.

2° Ou bien l’on veut indiquer que telle quantité est du double, du triple, etc. _plus grande_ que telle autre. Dans ce cas le latin emploie un comparatif accompagné des mêmes expressions à l’ablatif (voy. Synt., § 378).

- Ex. : _Altero tanto major_, plus grand du double, m. à m. plus grand de deux fois autant.
- _Ter tanto major_, plus grand du triple.
- _Quater tanto major_, plus grand du quadruple#footnote[Pour les _adverbes numéraux_, voy. § 97.], etc.

== EXPRESSION DES FRACTIONS

#sect(142) Pour exprimer les fractions, le latin se sert de plusieurs procédés ;

#sect(143) Si le numérateur est 1, on se contente d’exprimer le dénominateur par le nombre ordinal accompagné de _pars_.

- Ex. : _Dimidia pars_, $1/2$ ou la moitié ;
- _Tertia pars_, $1/3$ ou le tiers ;
- _Quarta pars_, $1/4$ ou le quart, etc.

(_Pars_ peut être sous-entendu, sauf avec _dimidia_.)

#remarque[On trouve aussi les expressions : _dimidia quarta_, $1/8$ ou le huitième, m. à m. la moitié du quart ou d’un quart ; _tertia septima_, $1/21$ ou le vingt et unième, m. à m. le tiers d’un septième.]

#sect(144) Quand le dénominateur surpasse le numérateur d’une unité, on dit :

- _Duæ partes_, $2/3$ ou les deux tiers ;
- _Tres partes_, $3/4$ ou les trois quarts ;
- _Quattuor partes_, $4/5$ ou les quatre cinquièmes.

#remarque[Toutefois on trouve aussi l’expression _pars dimidia et tertia_ pour désigner les $5/6$ (m. à m. $1/2 + 1/3$).]

#sect(145) Les autres fractions peuvent s’exprimer comme en français.

- Ex. : _Duæ septimæ_, $2/7$ ou les deux septièmes ;
- _Tres septimæ_, $3/7$ ou les trois septièmes, etc.,

et en exprimant _partes_ :

- _Quintæ partes horæ tres_, les trois cinquièmes d’une heure.

#sect(146) Pour les fractions de 12, voy. _Appendice_ (Monnaies).
