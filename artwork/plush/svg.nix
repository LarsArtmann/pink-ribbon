# SVG artwork for one frame of the plush pink ribbon bow sprite.
# Logical canvas is 160 x 136 and the knot centre is pinned to (80, 46)
# in every frame, so the bow never translates during the loop.
lib: {
  frame,
  frames,
}: let
  # Sine sampled at twelfths of a full turn; covers all cyclic values.
  sinTab = [0.0 0.5 0.866025 1.0 0.866025 0.5 0.0 (-0.5) (-0.866025) (-1.0) (-0.866025) (-0.5)];
  mod = a: b: a - (a / b) * b;
  sinAt = k: builtins.elemAt sinTab (mod k frames);
  cosAt = k: sinAt (k + (frames / 4));
  # Keep printed numbers short and stable across frames.
  r3 = v: 0.001 * builtins.floor (1000.0 * v + 0.5);
  f = v: toString (r3 v);

  # Cyclic animation values; each is periodic over the full frame count.
  s1 = sinAt frame;
  s2 = sinAt (2 * frame);
  c2 = cosAt (2 * frame);
  breathe = r3 (1.0 + 0.02 * (s1 + 1.0)); # loops breathe 1.00 to 1.04
  swayL = r3 (4.6 * sinAt (frame + 2)); # tails sway around the knot
  swayR = r3 (-4.6 * sinAt (frame + 5));
  crawlX = r3 (2.4 * c2); # fur noise field drifts smoothly
  crawlY = r3 (2.0 * s2);
  napX = r3 (1.6 * c2); # plush nap texture drifts the other way
  napY = r3 (1.3 * s2);
  furSeed = frame + 3; # per-frame seed for the fuzzy outline
  furScale = f (2.6 + 0.5 * s2);

  breathL = "translate(48 37) scale(${f breathe}) translate(-48 -37)";
  breathR = "translate(112 37) scale(${f breathe}) translate(-112 -37)";

  # Plump round loops with a high crown, sloping into the knot and
  # leaving the classic V-notch above it; inner ends tuck behind the knot.
  wingL = "M 78 46 C 71 29 59 15.5 44 15.5 C 29 15.5 20.5 25.5 21 38.5 C 21.5 50.5 31 56.5 45 54.5 C 58 52.5 70 50 78 46 Z";
  wingR = "M 82 46 C 89 29 101 15.5 116 15.5 C 131 15.5 139.5 25.5 139 38.5 C 138.5 50.5 129 56.5 115 54.5 C 102 52.5 90 50 82 46 Z";
  knot = ''<ellipse cx="80" cy="46" rx="11.5" ry="10.5"/>'';
  # Tapered, gently curved tails with swallowtail notches.
  tailL = "M 78 46 C 65 58 55 77 49 100 C 50.5 95.5 53.5 90 56.5 85.5 C 59.5 90 61.5 94 64 97.5 C 69.5 82 73 65 75 52 Z";
  tailR = "M 82 46 C 95 58 105 77 111 100 C 109.5 95.5 106.5 90 103.5 85.5 C 100.5 90 98.5 94 96 97.5 C 90.5 82 87 65 85 52 Z";
in
  assert frames == 12; ''<svg xmlns="http://www.w3.org/2000/svg" width="320" height="272" viewBox="0 0 160 136">
 <defs>
  <radialGradient id="gWingL" cx="0.42" cy="0.3" r="0.9">
   <stop offset="0" stop-color="#ffe7f3"/>
   <stop offset="0.3" stop-color="#ffc3de"/>
   <stop offset="0.62" stop-color="#ff92c5"/>
   <stop offset="0.86" stop-color="#ff5ea6"/>
   <stop offset="1" stop-color="#ec4a93"/>
  </radialGradient>
  <radialGradient id="gWingR" cx="0.42" cy="0.3" r="0.9">
   <stop offset="0" stop-color="#ffdfef"/>
   <stop offset="0.3" stop-color="#ffbad9"/>
   <stop offset="0.62" stop-color="#ff89c0"/>
   <stop offset="0.86" stop-color="#fb58a1"/>
   <stop offset="1" stop-color="#e74590"/>
  </radialGradient>
  <radialGradient id="gKnot" cx="0.4" cy="0.34" r="0.95">
   <stop offset="0" stop-color="#fff2f8"/>
   <stop offset="0.32" stop-color="#ffcbe4"/>
   <stop offset="0.66" stop-color="#ff97c9"/>
   <stop offset="1" stop-color="#f2539e"/>
  </radialGradient>
  <linearGradient id="gTL" gradientUnits="userSpaceOnUse" x1="74" y1="52" x2="55" y2="100">
   <stop offset="0" stop-color="#ff8cc2"/>
   <stop offset="0.5" stop-color="#ff7ab8"/>
   <stop offset="1" stop-color="#ec4b94"/>
  </linearGradient>
  <linearGradient id="gTR" gradientUnits="userSpaceOnUse" x1="86" y1="52" x2="105" y2="100">
   <stop offset="0" stop-color="#ff8cc2"/>
   <stop offset="0.5" stop-color="#ff7ab8"/>
   <stop offset="1" stop-color="#ec4b94"/>
  </linearGradient>
  <filter id="fFur" x="-10%" y="-10%" width="120%" height="120%" color-interpolation-filters="sRGB">
   <feTurbulence type="fractalNoise" baseFrequency="0.55 0.85" numOctaves="2" seed="${toString furSeed}" result="n"/>
   <feDisplacementMap in="SourceGraphic" in2="n" scale="${furScale}" xChannelSelector="R" yChannelSelector="G"/>
  </filter>
  <filter id="fGlow" x="-40%" y="-40%" width="180%" height="180%" color-interpolation-filters="sRGB">
   <feGaussianBlur stdDeviation="2.6"/>
  </filter>
  <filter id="fB1" x="-60%" y="-60%" width="220%" height="220%" color-interpolation-filters="sRGB">
   <feGaussianBlur stdDeviation="1.2"/>
  </filter>
  <filter id="fB2" x="-90%" y="-90%" width="280%" height="280%" color-interpolation-filters="sRGB">
   <feGaussianBlur stdDeviation="2.4"/>
  </filter>
  <filter id="fNapA" x="0%" y="0%" width="100%" height="100%" color-interpolation-filters="sRGB">
   <feTurbulence type="fractalNoise" baseFrequency="0.8 1.05" numOctaves="2" seed="21" result="n"/>
   <feOffset in="n" dx="${f napX}" dy="${f napY}" result="n2"/>
   <feColorMatrix in="n2" type="matrix" values="0 0 0 0 1  0 0 0 0 0.86  0 0 0 0 0.93  0 0 0 0.85 -0.26"/>
  </filter>
  <filter id="fNapB" x="0%" y="0%" width="100%" height="100%" color-interpolation-filters="sRGB">
   <feTurbulence type="fractalNoise" baseFrequency="0.09 0.26" numOctaves="3" seed="47" result="n"/>
   <feOffset in="n" dx="${f (0.0 - napX)}" dy="${f (0.0 - napY)}" result="n2"/>
   <feColorMatrix in="n2" type="matrix" values="0 0 0 0 0.88  0 0 0 0 0.3  0 0 0 0 0.6  0 0 0 0.65 -0.18"/>
  </filter>
  <clipPath id="cWL"><path d="${wingL}"/></clipPath>
  <clipPath id="cWR"><path d="${wingR}"/></clipPath>
  <clipPath id="cK">${knot}</clipPath>
  <clipPath id="cTL"><path d="${tailL}"/></clipPath>
  <clipPath id="cTR"><path d="${tailR}"/></clipPath>
 </defs>
 <g filter="url(#fFur)">
  <g fill="#ffc2dd" opacity="0.4" filter="url(#fGlow)">
   <path d="${tailL}"/><path d="${tailR}"/><path d="${wingL}"/><path d="${wingR}"/>${knot}
  </g>
  <g fill="none" stroke="#d94389" stroke-width="3.2" opacity="0.85" filter="url(#fB1)">
   <path d="${tailL}"/><path d="${tailR}"/><path d="${wingL}"/><path d="${wingR}"/>${knot}
  </g>
  <g transform="rotate(${f swayL} 74 50)">
   <g clip-path="url(#cTL)">
    <path d="${tailL}" fill="url(#gTL)"/>
    <rect x="42" y="36" width="50" height="74" filter="url(#fNapA)" opacity="0.6"/>
    <rect x="42" y="36" width="50" height="74" filter="url(#fNapB)" opacity="0.4"/>
    <ellipse cx="74" cy="49" rx="11" ry="6" fill="#c73d80" opacity="0.5" filter="url(#fB2)"/>
    <path d="M 73 50 C 63 62 55 79 49 96" fill="none" stroke="#ffdcee" stroke-width="2.2" opacity="0.6" filter="url(#fB1)"/>
    <path d="M 72 56 C 70 70 68 82 65 92" fill="none" stroke="#d84089" stroke-width="2.4" opacity="0.22" filter="url(#fB2)"/>
    <ellipse cx="56.5" cy="87" rx="4.4" ry="2.8" fill="#c73d80" opacity="0.45" transform="rotate(-14 56.5 87)" filter="url(#fB1)"/>
   </g>
  </g>
  <g transform="rotate(${f swayR} 86 50)">
   <g clip-path="url(#cTR)">
    <path d="${tailR}" fill="url(#gTR)"/>
    <rect x="70" y="36" width="50" height="74" filter="url(#fNapA)" opacity="0.6"/>
    <rect x="70" y="36" width="50" height="74" filter="url(#fNapB)" opacity="0.4"/>
    <ellipse cx="86" cy="49" rx="11" ry="6" fill="#c73d80" opacity="0.5" filter="url(#fB2)"/>
    <path d="M 87 50 C 97 62 105 79 111 96" fill="none" stroke="#ffdcee" stroke-width="2.2" opacity="0.6" filter="url(#fB1)"/>
    <path d="M 88 56 C 90 70 92 82 95 92" fill="none" stroke="#d84089" stroke-width="2.4" opacity="0.22" filter="url(#fB2)"/>
    <ellipse cx="103.5" cy="87" rx="4.4" ry="2.8" fill="#c73d80" opacity="0.45" transform="rotate(14 103.5 87)" filter="url(#fB1)"/>
   </g>
  </g>
  <g transform="${breathL}">
   <g clip-path="url(#cWL)">
    <path d="${wingL}" fill="url(#gWingL)"/>
    <rect x="14" y="10" width="70" height="54" filter="url(#fNapA)" opacity="0.6"/>
    <rect x="14" y="10" width="70" height="54" filter="url(#fNapB)" opacity="0.5"/>
    <path d="M 76 44 C 70 29 58 16.5 44 16.5" fill="none" stroke="#ffdcee" stroke-width="1.6" opacity="0.5" filter="url(#fB1)"/>
    <ellipse cx="44" cy="52" rx="23" ry="7.5" fill="#dd4489" opacity="0.32" filter="url(#fB2)"/>
    <ellipse cx="68" cy="42" rx="10" ry="6" fill="#d84089" opacity="0.32" transform="rotate(-28 68 42)" filter="url(#fB2)"/>
    <ellipse cx="35" cy="25" rx="9.5" ry="4.8" fill="#fff0f7" opacity="0.62" transform="rotate(-16 35 25)" filter="url(#fB1)"/>
    <circle cx="32" cy="23" r="1.5" fill="#fff7fb" opacity="0.5" filter="url(#fB1)"/>
   </g>
  </g>
  <g transform="${breathR}">
   <g clip-path="url(#cWR)">
    <path d="${wingR}" fill="url(#gWingR)"/>
    <rect x="76" y="10" width="70" height="54" filter="url(#fNapA)" opacity="0.6"/>
    <rect x="76" y="10" width="70" height="54" filter="url(#fNapB)" opacity="0.5"/>
    <path d="M 84 44 C 90 29 102 16.5 116 16.5" fill="none" stroke="#ffdcee" stroke-width="1.6" opacity="0.5" filter="url(#fB1)"/>
    <ellipse cx="116" cy="52" rx="23" ry="7.5" fill="#dd4489" opacity="0.32" filter="url(#fB2)"/>
    <ellipse cx="92" cy="42" rx="10" ry="6" fill="#d84089" opacity="0.32" transform="rotate(28 92 42)" filter="url(#fB2)"/>
    <ellipse cx="95" cy="25" rx="9.5" ry="4.8" fill="#fff0f7" opacity="0.62" transform="rotate(16 95 25)" filter="url(#fB1)"/>
    <circle cx="98" cy="23" r="1.5" fill="#fff7fb" opacity="0.5" filter="url(#fB1)"/>
   </g>
  </g>
  <ellipse cx="80" cy="53" rx="16" ry="6" fill="#c73d80" opacity="0.45" filter="url(#fB2)"/>
  <g clip-path="url(#cK)">
   <g fill="url(#gKnot)">${knot}</g>
   <rect x="64" y="30" width="32" height="32" filter="url(#fNapA)" opacity="0.7"/>
   <rect x="64" y="30" width="32" height="32" filter="url(#fNapB)" opacity="0.5"/>
   <ellipse cx="80" cy="53.5" rx="8" ry="3.4" fill="#d84089" opacity="0.45" filter="url(#fB1)"/>
   <ellipse cx="85" cy="40" rx="5" ry="2.8" fill="#fff0f7" opacity="0.8" transform="rotate(15 85 40)" filter="url(#fB1)"/>
   <ellipse cx="76" cy="52" rx="4.5" ry="2" fill="#ff9fce" opacity="0.4" filter="url(#fB1)"/>
  </g>
 </g>
</svg>''
