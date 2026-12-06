#import "theme.typ": *
#show: branded

#let panel-w = 245pt
#let plane-h = 34pt

#let soldering-panel = box(width: panel-w)[
  #align(center)[
    #title[Soldering two full planes] \
    #label[semantic equivalence]
  ]
  #v(14pt)
  #align(center)[
    #box(width: panel-w, height: 132pt)[
      // Top plane
      #place(top + left, dy: 27pt)[
        #rect(width: panel-w, height: plane-h, stroke: 0.9pt + navy, fill: infra)[
          #align(center + horizon)[#stack([System A / Specification], [full behaviour])]
        ]
      ]
      // Continuous rigid seam
      #place(top + left, dy: 27pt + plane-h)[
        #rect(width: panel-w, height: 10pt, stroke: none, fill: navy)[
          #align(center + horizon)[#text(font: "JetBrains Mono", size: 7pt, fill: white)[continuous seam · total equivalence]]
        ]
      ]
      // Bottom plane
      #place(top + left, dy: 27pt + plane-h + 10pt)[
        #rect(width: panel-w, height: plane-h, stroke: 0.9pt + navy, fill: infra)[
          #align(center + horizon)[#stack([System B / Implementation], [full behaviour])]
        ]
      ]
    ]
  ]
  #v(6pt)
  #align(center)[
    #label[every detail must align at once] \
    #label[brittle · hard to reach · often undecidable]
  ]
]

#let rivet(x, cap) = {
  // Vertical rivet shaft across the gap (border to border: 34pt -> 98pt)
  place(top + left, dx: x, dy: 34pt)[
    #line(start: (0pt, 0pt), end: (0pt, 64pt), stroke: 1.8pt + navy)
  ]
  // Top rivet head straddling top plane's bottom edge (y = 34pt)
  place(top + left, dx: x - 4pt, dy: 30pt)[
    #circle(radius: 4pt, fill: navy, stroke: 1pt + white)
  ]
  // Bottom rivet head straddling bottom plane's top edge (y = 98pt)
  place(top + left, dx: x - 4pt, dy: 94pt)[
    #circle(radius: 4pt, fill: navy, stroke: 1pt + white)
  ]
  // Symbol pill on the shaft
  place(top + left, dx: x - 28pt, dy: 48pt)[
    #box(width: 56pt)[
      #align(center)[
        #rect(inset: (x: 5pt, y: 2.5pt), fill: white, stroke: 0.8pt + navy)[
          #text(font: "JetBrains Mono", size: 7.5pt, fill: navy)[#cap]
        ]
      ]
    ]
  ]
}

#let riveting-panel = box(width: panel-w)[
  #align(center)[
    #title[Riveting through reachable symbols] \
    #label[Enamel · CUE symbolic envelope]
  ]
  #v(14pt)
  #align(center)[
    #box(width: panel-w, height: 132pt)[
      // Open expression space between planes
      #place(top + left, dy: 34pt)[
        #rect(
          width: panel-w,
          height: 64pt,
          fill: infra,
          stroke: (paint: gray, thickness: 0.8pt, dash: "dashed"),
        )
      ]
      // Top plane
      #place(top + left, dy: 0pt)[
        #rect(width: panel-w, height: plane-h, stroke: 0.9pt + navy, fill: white)[
          #align(center + horizon)[#pad(bottom: 3pt)[#stack([Intent / System A], [constraints · policies · specs])]]
        ]
      ]
      // Bottom plane
      #place(top + left, dy: 98pt)[
        #rect(width: panel-w, height: plane-h, stroke: 0.9pt + navy, fill: white)[
          #align(center + horizon)[#pad(top: 3pt)[#stack([Real System B], [code · schemas · runtime])]]
        ]
      ]
      // Three discrete CUE rivets
      #rivet(45pt, [types])
      #rivet(122.5pt, [imports])
      #rivet(200pt, [schemas])
      // Expression space label sitting cleanly on top of shafts
      #place(top + center, dy: 74pt)[
        #rect(inset: (x: 6pt, y: 2pt), fill: infra, stroke: none)[
          #text(font: "JetBrains Mono", size: 7pt, fill: gray)[expression space · free to evolve between rivets]
        ]
      ]
    ]
  ]
  #v(6pt)
  #align(center)[
    #label[pin reachable, checkable symbols in CUE] \
    #label[deterministic at rivets · open elsewhere]
  ]
]

#grid(
  columns: (auto, 36pt, auto),
  align: top,
  soldering-panel,
  align(center + horizon)[#pad(top: 90pt)[#text(font: "JetBrains Mono", size: 10pt, fill: gray)[vs]]],
  riveting-panel,
)
