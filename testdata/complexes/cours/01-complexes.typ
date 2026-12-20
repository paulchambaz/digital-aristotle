#import "/typ/template.typ": *

#show: report.with(
  title: [ Les nombres complexes ],
  course: [ Nombres complexes ],
  university: [ Cours de test ],
  reference: [ 01 ],
)

== Forme algébrique

#sect(1) Tout nombre complexe $z$ s'écrit de façon unique $z = a + i b$ avec $a$ et $b$ réels et $i^2 = -1$. Le réel $a$ est la partie réelle de $z$, le réel $b$ sa partie imaginaire.

#sect(2) On calcule avec $i$ comme avec une lettre, en remplaçant $i^2$ par $-1$. Pour écrire un quotient sous forme algébrique, on multiplie numérateur et dénominateur par le conjugué du dénominateur : $overline(a + i b) = a - i b$.

== Module et argument

#sect(3) Le module de $z = a + i b$ est $|z| = sqrt(a^2 + b^2)$. Si $z != 0$, un argument de $z$ est un réel $theta$ tel que $z = |z| (cos theta + i sin theta)$ ; il est défini à $2 pi$ près.

#sect(4) On note $e^(i theta) = cos theta + i sin theta$. Tout complexe non nul s'écrit $z = r e^(i theta)$ avec $r = |z| > 0$ : c'est la forme exponentielle. On a $e^(i theta) e^(i theta') = e^(i (theta + theta'))$.

== Équations du second degré

#sect(5) Soit $a z^2 + b z + c = 0$ avec $a, b, c$ réels et $a != 0$, et $Delta = b^2 - 4 a c$. Si $Delta > 0$, deux solutions réelles ; si $Delta = 0$, une solution double $-b / (2 a)$.

#sect(6) Si $Delta < 0$, deux solutions complexes conjuguées : $z = (-b plus.minus i sqrt(-Delta)) / (2 a)$.
