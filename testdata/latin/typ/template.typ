// Template d'étude : cours, exercices, examens. Dérivé de td-template / cours-template du wiki.
// Corrigé : typst compile --input corrige=true fichier.typ fichier-corrige.pdf

#let corrige = sys.inputs.at("corrige", default: "false") == "true"

// Export HTML (site) : typst y SUPPRIME le contenu de align, pad, rect et grid. Compilé avec
// --input html=1, on ne garde que leur contenu.
#let html-export = sys.inputs.at("html", default: none) != none

#let report(
  title: none,
  course: none,
  authors: ("Paul Chambaz",),
  university: none,
  reference: none,
  numbered: false,
  marks: false,
  doc,
) = {
  set text(size: 11pt, lang: "fr", font: "New Computer Modern")
  set enum(numbering: "1. a.")
  set list(marker: [--])
  set par(justify: true)
  if numbered {
    set heading(numbering: (..nums) => {
      let n = nums.pos()
      if n.len() == 2 { numbering("I", n.at(1)) }
      else if n.len() == 3 { numbering("A", n.at(2)) }
      else if n.len() == 4 { numbering("1", n.at(3)) }
    })
  }
  // Repères de recalage du scan (le site) : 4 cibles à deux cercles imbriqués (6 mm et 3 mm), damier
  // noir/blanc, le cœur inversé par rapport à l'anneau extérieur ; centres à 10 mm des bords.
  let repere = if marks {
    let r = 3mm
    let quart(a0, rad) = polygon(fill: black, stroke: none, (rad, rad),
      ..range(0, 13).map(i => (rad + rad * calc.cos(a0 + i * 90deg / 12), rad - rad * calc.sin(a0 + i * 90deg / 12))))
    let cible = box(width: 2 * r, height: 2 * r, {
      place(top + left, circle(radius: r, fill: white, stroke: 0.5pt + black))
      place(top + left, quart(0deg, r)); place(top + left, quart(180deg, r))
      place(top + left, dx: r / 2, dy: r / 2, circle(radius: r / 2, fill: white, stroke: none))
      place(top + left, dx: r / 2, dy: r / 2, quart(90deg, r / 2)); place(top + left, dx: r / 2, dy: r / 2, quart(270deg, r / 2))
    })
    // Chaque coin porte 1 (haut-gauche), 2 (haut-droite), 3 (bas-gauche) ou 4 (bas-droite) petits points,
    // du côté intérieur de la page : le site reconnaît ainsi une feuille posée à l'envers.
    let points(n) = stack(dir: ltr, spacing: 0.8mm, ..range(n).map(_ => circle(radius: 0.5mm, fill: black, stroke: none)))
    let gauche(n) = grid(columns: 2, column-gutter: 1.5mm, align: horizon, cible, points(n))
    let droite(n) = grid(columns: 2, column-gutter: 1.5mm, align: horizon, points(n), cible)
    {
      place(top + left, dx: 7mm, dy: 7mm, gauche(1))
      place(top + right, dx: -7mm, dy: 7mm, droite(2))
      place(bottom + left, dx: 7mm, dy: -7mm, gauche(3))
      place(bottom + right, dx: -7mm, dy: -7mm, droite(4))
    }
  } else { none }
  set page(
    background: repere,
    numbering: "1",
    margin: (x: 2cm, y: 3cm),
    header: [
      #set text(weight: 400, size: 10pt)
      #stack(dir: ttb,
        stack(dir: ltr, course, h(1fr), [#authors.join(", ", last: " & ")]),
        v(.1cm),
        line(length: 100%, stroke: .4pt),
      )
    ],
    footer: [
      #set text(weight: 400, size: 10pt)
      #stack(dir: ltr, university, h(1fr), [#context counter(page).display("1")], h(1fr), reference)
    ],
  )
  // Export HTML : de vrais titres, le style est celui du site.
  show heading.where(level: 2): it => if html-export { html.elem("h2", it.body) } else { block(width: 100%)[
    #v(0.3cm)
    #set align(center)
    #set text(13pt, weight: 500)
    #smallcaps(if it.numbering != none [#counter(heading).display() -- #it.body] else [#it.body])
    #v(0.2cm)
  ] }
  show heading.where(level: 3): it => if html-export { html.elem("h3", it.body) } else { text(size: 11pt, weight: "regular", style: "italic",
    if it.numbering != none [#counter(heading).display(). #it.body.] else [#it.body.]) }
  show heading.where(level: 4): it => if html-export { html.elem("h4", it.body) } else { text(size: 11pt, weight: "regular", style: "italic",
    h(1em) + [(] + it.body + [)]) }

  show align: it => if html-export { it.body } else { it }
  show pad: it => if html-export { it.body } else { it }
  show rect: it => if html-export { it.body } else { it }
  show grid: it => if html-export { it.children.map(c => c.at("body", default: c)).join([ ]) } else { it }
  if not html-export {
    align(center)[
      #v(.3cm)
      #rect(inset: .4cm, stroke: .4pt)[= #title]
      #v(.6cm)
    ]
  }
  doc
}

// ---- blocs de cours ---------------------------------------------------
#let bloc(classe, etiquette, body) = html.elem("div", attrs: (class: classe, data-label: etiquette), body)

// Un cadre : une étiquette libre, une couleur pour le site, un trait.
//   #encadre("Lemme", couleur: "violet", trait: "plein")[ … ]
// couleur : vert, or, bleu, violet, rouge, gris (sur le site ; le papier reste noir et blanc).
// trait : plein (bordure et fond), pointille (bordure en pointillés), filet (un trait à gauche).
#let couleurs = ("vert", "or", "bleu", "violet", "rouge", "gris")
#let traits = ("plein", "pointille", "filet")
#let encadre(etiquette, couleur: "vert", trait: "plein", body) = {
  assert(couleur in couleurs, message: "encadre : couleur inconnue « " + couleur + " », au choix : " + couleurs.join(", "))
  assert(trait in traits, message: "encadre : trait inconnu « " + trait + " », au choix : " + traits.join(", "))
  if html-export {
    html.elem("div", attrs: (class: "cadre", data-label: etiquette, data-couleur: couleur, data-trait: trait), body)
  } else if trait == "filet" {
    block(width: 100%, inset: (left: 10pt, y: 3pt), stroke: (left: .5pt + black), breakable: true)[#emph[#etiquette.] #body]
  } else {
    let stroke = if trait == "pointille" { (paint: black, thickness: .5pt, dash: "dashed") } else { .5pt + black }
    block(width: 100%, inset: 8pt, stroke: stroke, breakable: true)[#text(weight: "bold")[#etiquette.] #body]
  }
}
// L'étiquette, suivie d'un nom s'il y en a un : « Théorème (Bolzano) ».
#let nomme(etiquette, nom) = if nom == none { etiquette } else { etiquette + " (" + nom + ")" }

#let regle(body) = encadre("Règle", couleur: "vert", trait: "plein", body)
#let remarque(body) = encadre("Remarque", couleur: "or", trait: "pointille", body)
#let notes(body) = encadre("Théorie", couleur: "or", trait: "pointille", body)
#let definition(nom: none, body) = encadre(nomme("Définition", nom), couleur: "bleu", trait: "plein", body)
#let theoreme(nom: none, body) = encadre(nomme("Théorème", nom), couleur: "violet", trait: "plein", body)
#let propriete(nom: none, body) = encadre(nomme("Propriété", nom), couleur: "vert", trait: "plein", body)
#let demonstration(body) = encadre("Démonstration", couleur: "gris", trait: "filet", body)
#let exemple(body) = encadre("Exemple", couleur: "or", trait: "filet", body)
#let exercice(nom: none, body) = encadre(nomme("Exercice", nom), couleur: "bleu", trait: "pointille", body)
#let methode(body) = encadre("Méthode", couleur: "vert", trait: "pointille", body)
#let attention(body) = encadre("Attention", couleur: "rouge", trait: "plein", body)

// ---- latin ----------------------------------------------------------
#let lat(body) = emph(body)                       // un mot ou une phrase latine
#let tr(body) = [« #body »]                       // traduction
#let sect(n) = if html-export { html.elem("span", attrs: (class: "sect"), [§ #n]) } else { text(size: 9pt, weight: "bold")[§ #n] }  // renvoi à un paragraphe du livre

// Tableau de paradigme : #paradigme(("", "Singulier", "Pluriel"), ("Nom.", "rosa", "rosae"), ...)
#let paradigme(head, ..rows) = {
  set text(size: 10.5pt)
  let t = table(
    columns: head.len(),
    align: (x, y) => if x == 0 { left } else { center },
    stroke: (x, y) => (top: if y == 0 { 1pt }, bottom: if y == 0 { .5pt }),
    table.header(..head.map(h => strong(h))),
    ..rows.pos().flatten().enumerate().map(((i, c)) => if calc.rem(i, head.len()) == 0 { c } else { emph(c) }),
  )
  if html-export { html.elem("div", attrs: (class: "paradigme"), t) } else { align(center, t) }
}

// ---- exercices et examens -----------------------------------------------
// Pas de la grille de points : NE JAMAIS le changer. On ajuste le nombre de lignes (hauteur du cadre).
#let dot-step = 0.6cm
#let dot-radius = 0.7pt

// Cadre de réponse pointé : `lines` lignes de dot-step. Chaque point est dessiné à sa position exacte
// (pas de motif en tuile, que le rendu arrondit au pixel) : centré dans sa case, et la grille entière
// est centrée dans le cadre (le reste de largeur est réparti à égalité à gauche et à droite).
// Une ligne = un bloc : le cadre se coupe proprement entre deux pages. Noir et blanc, points gris.
// Corrigé (--input corrige=true) : affiche la réponse à la place.
// Lus par le site (typst query) : le nœud de l'exercice et les points de la question en cours.
#let exam-node = state("exam-node", none)
#let exam-points = state("exam-points", 0)

#let answer(lines: 4, body) = {
  if corrige {
    block(breakable: true, width: 100%, stroke: 1pt + black, inset: 1em)[#emph[Réponse.] #body]
  } else {
    v(.2cm)
    context {
      let x0 = here().position().x
      let w = page.width - 2 * x0
      // position du cadre, lue par le site pour ne lire que les réponses
      [#metadata((page: here().page(), x: x0.pt(), y: here().position().y.pt(), w: w.pt(), h: (lines * dot-step).pt(), points: exam-points.get(), node: exam-node.get())) <answer-box>]
      let n = calc.floor(w / dot-step)
      let off = (w - n * dot-step) / 2
      set block(above: 0pt, below: 0pt)
      for i in range(lines) {
        block(width: w, height: dot-step, breakable: false,
          stroke: (left: .6pt + black, right: .6pt + black,
                   top: if i == 0 { .6pt + black } else { none },
                   bottom: if i == lines - 1 { .6pt + black } else { none }), {
          for j in range(n) {
            place(top + left, dx: off + (j + 0.5) * dot-step - dot-radius, dy: dot-step / 2 - dot-radius,
              circle(radius: dot-radius, fill: luma(120), stroke: none))
          }
        })
      }
    }
  }
}

#let exo(titre, pts, noeud: none, body) = [
  #exam-node.update(noeud)
  == #titre #h(1fr) #text(size: 10pt, weight: "regular")[(#pts pts)]
  #body
]

#let question(pts, body) = [
  #exam-points.update(pts)
  #block(above: 1em)[#strong[Question] #text(size: 10pt)[(#pts pts)]. #body]
]

// Bandeau d'examen : durée, barème, consignes
#let consignes(duree: none, total: none, extra: none) = block(width: 100%, inset: 8pt, stroke: .5pt + black)[
  #grid(columns: (1fr, 1fr), [*Durée* : #duree], align(right)[*Barème* : #total points])
  #if extra != none [#v(.1cm) #extra]
  #v(.1cm)
  #text(size: 9pt)[Sans document ni dictionnaire. Rends ta copie à la fin du temps imparti, même incomplète.]
]

// ---- raccourcis pour écrire un sujet vite -------------------------------------------------
// Sujet complet : titre, durée, barème, nœuds, repères de scan et bandeau, en un seul appel.
// (le site lit `duree: "N min"` et `total: N` dans cet appel.)
#let examen(title: none, duree: "10 min", total: 20, noeuds: none, kind: "Examen", doc) = report(
  marks: true,
  title: [ #kind -- #title ],
  course: [ Grammaire latine ],
  university: [ Riemann & Goelzer ],
  reference: [ Durée : #duree ],
  {
    consignes(duree: duree, total: total,
      extra: [Nœuds évalués : #noeuds. Pénalité : 1 point par minute de dépassement.])
    doc
  },
)

// Question + cadre de réponse + corrigé, en un seul appel : #qa(4, lines: 5)[énoncé][corrigé]
#let qa(pts, lines: 4, q, a) = { question(pts, q); answer(lines: lines, a) }

// Traduction, dans les deux sens : sens: "lat-fr" (version) ou "fr-lat" (thème).
// `donnes` : mots ou constructions HORS des notions évaluées, donnés dans l'énoncé (ex. ("scribo": "écrire")).
// Le vocabulaire que l'élève est censé connaître n'est jamais donné.
#let traduction(pts, sens: "lat-fr", lines: 6, donnes: (:), texte, corrige) = {
  let consigne = if sens == "lat-fr" { [Traduis en français.] } else { [Traduis en latin.] }
  let corps = if sens == "lat-fr" { lat(texte) } else { texte }
  exam-points.update(pts)
  block(above: 1em)[#strong[#if sens == "lat-fr" [Version] else [Thème]] #text(size: 10pt)[(#pts pts)]. #consigne
    #block(inset: (left: 1em), corps)
    #if donnes.len() > 0 [
      #block(inset: (left: 1em), text(size: 10pt)[#emph[Mots donnés :] #donnes.pairs().map(((k, v)) => [#lat[#k] : #v]).join[ ; ].])
    ]
  ]
  answer(lines: lines, corrige)
}
