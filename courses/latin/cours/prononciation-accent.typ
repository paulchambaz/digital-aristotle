#import "/typ/template.typ": *

#show: report.with(
  title: [ Prononciation, quantité et accent tonique ],
  course: [ Grammaire latine ],
  university: [ Riemann & Goelzer ],
  reference: [ §§ 1 à 21 ],
)

== Partie 1 : l'écriture

#regle[En latin, les lettres sont les *mêmes* qu'en français. Le seul caractère qui n'existe pas en français est #lat[æ]. #sect(1)]

#remarque[Dans les textes latins publiés en France, on distingue par des signes spéciaux le #lat[j] de l'#lat[i] et le #lat[v] de l'#lat[u] ; les Latins ne le faisaient pas : ils ne connaissaient que #lat[i] et #lat[u]. #sect(1)]

#remarque[Les caractères #lat[y] et #lat[z] ne se trouvent que dans les mots latins d'origine grecque : #lat[hyacinthus] (hyacinthe), #lat[pyramis] (pyramide), #lat[zephyrus] (zéphyr). On écrit toujours #lat[silva] (forêt), #lat[lacrima] (larme), #lat[stilus] (style, l'outil à écrire). #sect(1)]

#regle[La majuscule s'écrit pour les noms propres, mais aussi pour les adjectifs et les adverbes qui en dérivent : #lat[Latinus] (latin), #lat[Latine] (en latin). #sect(2)]

#regle[La ponctuation est la même qu'en français ; en revanche le latin n'avait pas de signes orthographiques correspondant à nos *accents*. #sect(3)]

== Partie 2 : voyelles longues et brèves, diphtongues

#regle[Une voyelle est *brève* ou *longue*. On note aujourd'hui la brève par ˘ et la longue par ¯ : #lat[rōsă] (rose), #lat[pūrā] (pure). #sect(4)]

#regle[Une voyelle peut parfois se prononcer indifféremment longue ou brève : elle est dite *commune*, notée ⏑. Exemple : #lat[fuerīs] (tu auras été) se dit #lat[fuerīs] ou #lat[fuerĭs]. #sect(5)]

#remarque[Les règles qui disent quelles voyelles sont longues ou brèves sont dans les « Notions de prosodie » à la fin du livre (§§ 501 et suivants).]

#regle[Les seules diphtongues du latin sont #lat[æ], #lat[au], #lat[œ], #lat[ei], #lat[eu], #lat[ui]. Très peu de mots ont #lat[ei], #lat[eu], #lat[ui] en diphtongue. Les diphtongues sont toujours *longues*. #sect(6)]

== Partie 3 : les consonnes

=== Les différents ordres

#regle[#lat[b] et #lat[p], #lat[d] et #lat[t], #lat[g] et #lat[c] sont les consonnes *muettes* : on ne peut les prononcer sans une voyelle avant ou après. #sect(7)]

#paradigme(("Ordre", "Consonnes", "Faibles (douces)", "Fortes (dures)"),
  ("Labiales", "b, p", "b", "p"),
  ("Dentales", "d, t", "d", "t"),
  ("Gutturales", "g, c", "g", "c"))

=== La consonne double

#regle[#lat[c] suivi de #lat[s] s'écrit #lat[x], qu'on appelle pour cela consonne *double*. #sect(8)
- #lat[dux] (général) est pour #lat[duc-s] (génitif #lat[ducis]) ;
- #lat[dixi] (parfait de #lat[dico], je dis) est pour #lat[dicsi].]

=== Quand deux consonnes se rencontrent

#regle[Dans le corps d'un mot, deux consonnes différentes qui se rencontrent peuvent se substituer l'une à l'autre : #sect(9)
+ Devant #lat[s] ou #lat[t], #lat[b] devient #lat[p] : #lat[scribo] (j'écris), parfait #lat[scripsi] (pour #lat[scribsi]), supin #lat[scriptum] (pour #lat[scribtum]).
+ Devant #lat[t], #lat[g] et #lat[h] deviennent #lat[c] : #lat[rego] (je dirige), supin #lat[rectum] (pour #lat[regtum]) ; #lat[traho] (je tire), supin #lat[tractum] (pour #lat[trahtum]).
+ Devant #lat[s], #lat[g] et #lat[h] deviennent aussi #lat[c] : #lat[rexi] (se prononce #lat[recsi]), pour #lat[reg-si] ; #lat[traxi] (se prononce #lat[tracsi]), pour #lat[trah-si].]

#remarque[Les changements de forme des prépositions dans les mots composés sont vus plus loin (§ 320).]

#regle[Devant #lat[s], #lat[d] et #lat[t] final se *suppriment*. #sect(10)
- #lat[lapis] (pierre), pour #lat[lapids], d'où le génitif #lat[lapidis] ;
- #lat[custos] (gardien), pour #lat[custods], génitif #lat[custodis] ;
- #lat[heres] (héritier), pour #lat[hereds], génitif #lat[heredis] ;
- #lat[paries] (muraille), pour #lat[pariets], génitif #lat[parietis].]

== Partie 4 : la prononciation

#regle[On prononce le latin « de classe », à peu près comme le français. Il faut cependant retenir cinq points. #sect(11)
+ La voyelle #lat[e] n'est *jamais* muette : #lat[pure] (purement) se dit #lat[puré].
+ *Toutes* les lettres se prononcent : #lat[rosis] (aux roses) se dit #lat[rosisse] ; #lat[sum] (je suis), #lat[somme] ; #lat[dant] (ils donnent), #lat[daute] ; #lat[est] (il est), #lat[este].
+ #lat[em] devant #lat[b] ou #lat[p], #lat[en] devant #lat[d] ou #lat[t] se disent comme le français « aim », « ain » : #lat[contemplor] (je contemple), #lat[contaimplor] ; #lat[vendo] (je vends), #lat[vaindo].
+ #lat[ch] se prononce toujours comme #lat[k] : #lat[pulcher] (beau), #lat[pulkère].
+ #lat[gn] et #lat[ll] n'ont jamais le son mouillé : #lat[pugna] (combat), #lat[pig-na] ; #lat[illa] (celle-là), #lat[il-la].]

#paradigme(("Latin", "Sens", "Se prononce"),
  ("pure", "purement", "puré"), ("rosis", "aux roses", "rosisse"), ("sum", "je suis", "somme"),
  ("dant", "ils donnent", "daute"), ("est", "il est", "este"), ("contemplor", "je contemple", "contaimplor"),
  ("vendo", "je vends", "vaindo"), ("pulcher", "beau", "pulkère"), ("pugna", "combat", "pig-na"),
  ("illa", "celle-là", "il-la"))

#remarque[La prononciation indiquée est celle des classes. Sur bien des points elle s'écarte de celle des Romains, mais on ne sait pas exactement comment on parlait à Rome dans la bonne société à l'époque classique.]

== Partie 5 : l'accent tonique

#regle[Dans chaque mot, il y a une syllabe sur laquelle la voix s'élève : c'est celle qui porte l'*accent tonique*. On la note aujourd'hui par un accent aigu (´) : #lat[dó-mi-nus], #lat[im-bél-lis]. #sect(12)]

#remarque[Pour bien prononcer le latin, comme toute langue, il faut faire sentir l'accent tonique : la syllabe accentuée est prononcée plus haut, comme une note plus aiguë. #sect(12)]

#regle[La place de l'accent tonique suit trois règles. #sect(13)
+ Un mot de *deux syllabes* a l'accent sur la *première* : #lat[méa] (ma), #lat[dómus] (maison).
+ Un mot de *plus de deux syllabes* a l'accent sur l'*avant-dernière* si elle contient une voyelle *longue*, ou une voyelle suivie de *deux consonnes* : #lat[Románi] (les Romains), #lat[imbéllis] (lâche).
+ Sinon, il a l'accent sur la syllabe qui précède l'avant-dernière : #lat[Dóminus] (maître).]

== Partie 6 : couper les mots

=== Les mots simples

#regle[Une consonne entre deux voyelles va avec la syllabe suivante : #lat[bo-nus] (bon), #lat[pa-ter] (père). #sect(19)]

#regle[Quand un groupe de consonnes se trouve entre deux voyelles, on rattache à la syllabe suivante les consonnes qui peuvent *commencer* un mot latin. #sect(19)
- #lat[pu-blicus], parce qu'il existe #lat[blandus] ;
- #lat[i-gnem], parce qu'il existe #lat[gnarus] ;
- #lat[pa-tri], parce qu'il existe #lat[tres] ;
- #lat[ca-stra], parce qu'il existe #lat[stratus] ;
- #lat[ve-speri], parce qu'il existe #lat[sperare].

Sinon on coupe au milieu du groupe : #lat[om-nis], #lat[doc-tus], #lat[scrip-si].]

=== Les mots composés

#regle[Dans un mot composé d'une préposition ou d'une particule, on coupe *après* la préposition ou la particule : #lat[ante-cedo] (je précède), #lat[dis-tribuo] (je distribue), #lat[di-spergo] (j'éparpille), #lat[red-eo] (je reviens), #lat[prod-est] (il est utile). #sect(19)]

#regle[Si la particule n'a plus sa forme complète, le mot composé est traité comme un mot simple : #lat[pæ-ninsula] (presqu'île, de #lat[pæne] et #lat[insula]), #lat[ta-metsi] (quoique, de #lat[tamen] et #lat[etsi]). #sect(19)]

#remarque[Un mot composé peut aussi être coupé ailleurs qu'après la particule ; on applique alors les règles des mots simples : #lat[pænin-sula] ou #lat[pæninsu-la].]

== Partie 7 : les mots, les nombres, les genres

#regle[Il y a *huit espèces de mots* : le substantif, l'adjectif, le pronom, le verbe, l'adverbe, la préposition, la conjonction et l'interjection. #sect(14)]

#regle[Les mots *variables* sont ceux dont la forme peut changer : le substantif, l'adjectif, le pronom et le verbe. #sect(15) #sect(16)
- #lat[rosa] (rose), #lat[rosæ] (roses) ;
- #lat[pulcher] (beau), #lat[pulchra] (belle) ;
- #lat[amat] (il aime), #lat[amant] (ils aiment).]

#regle[Le latin n'a *pas d'article*, ni défini ni indéfini : #lat[rosa] signifie tantôt « la rose », tantôt « une rose ». #sect(16)]

#regle[Les mots *invariables* sont ceux dont la forme ne change pas : l'adverbe, la préposition, la conjonction et l'interjection, comme en français. #sect(17) #sect(18)
- #lat[tandem] (enfin), #lat[ad] (vers), #lat[cum] (lorsque), #lat[heu] (hélas !).]

#regle[Les mots variables ont deux *nombres* : le singulier et le pluriel. #sect(20)]

#regle[Il y a trois *genres* : le masculin, le féminin et le neutre. Les noms neutres sont en général des noms de choses inanimées. #sect(21)]

#remarque[Quelques substantifs sont tantôt masculins, tantôt féminins : on dit qu'ils sont de *genre commun*. #lat[dux] (conducteur ou conductrice), #lat[heres] (héritier ou héritière), #lat[parens] (père ou mère). #sect(21)]
