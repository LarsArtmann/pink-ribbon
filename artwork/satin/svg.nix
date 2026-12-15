{lib}: let
  # sin(2*pi*k/12) tabulated for k = 0..11 because Nix has no trig.
  # Every animation term below completes whole cycles over the 12 frames,
  # so frame 11 flows back into frame 00 without a jump.
  sinTable = [
    0.0
    0.5
    0.866025
    1.0
    0.866025
    0.5
    0.0
    (-0.5)
    (-0.866025)
    (-1.0)
    (-0.866025)
    (-0.5)
  ];

  sinAt = k: lib.elemAt sinTable (lib.mod k 12);

  # Bow geometry on the logical 160x136 canvas, knot centred at (80, 46).
  loopL = "M70 35 C59 26 46 18 33 15.5 C21 14 13 23 14.5 34.5 C16 45 26 54 40 56 C52 57.5 63 51 69 45 Z";
  loopR = "M90 35 C101 26 114 18 127 15.5 C139 14 147 23 145.5 34.5 C144 45 134 54 120 56 C108 57.5 97 51 91 45 Z";
  tailL = "M68 48 C56 64 45 86 31 110 Q37.5 103 44 100.5 Q50 107.5 51 119 C61 99 70 72 74 52 Z";
  tailR = "M92 48 C104 64 115 86 129 110 Q122.5 103 116 100.5 Q110 107.5 109 119 C99 99 90 72 86 52 Z";

  satinStops = ''
    <stop offset="0" stop-color="#ffc9e0"/>
    <stop offset="0.42" stop-color="#ff9cc9"/>
    <stop offset="0.78" stop-color="#ff6fb4"/>
    <stop offset="1" stop-color="#f4479b"/>
  '';
  tailStops = ''
    <stop offset="0" stop-color="#ff8cc1"/>
    <stop offset="0.55" stop-color="#ff62a9"/>
    <stop offset="1" stop-color="#f0418f"/>
  '';
in
  {
    frame,
    frames,
  }:
    assert frames == 12 || throw "the flutter loop is tabulated for exactly 12 frames";
    let
      # Three sinusoid phases drive tail sway, loop breathing and shimmer.
      s1 = sinAt frame;
      s2 = sinAt (frame + 3);
      s3 = sinAt (frame + 6);

      # Animation parameters; floats are stringified for SVG interpolation.
      tailAngL = toString (4.6 * s1);
      tailAngR = toString (-4.2 * s2);
      tiltL = toString (1.4 * s2);
      tiltR = toString (-1.4 * s2);
      breathL = toString (1.02 + 0.02 * s2);
      breathR = toString (1.02 + 0.02 * s3);
      breathKnot = toString (1.0 + 0.015 * s1);
      glowOp = toString (0.45 + 0.15 * s1);
      shimmerX = toString (1.6 * s1);
      shimmerXR = toString (-1.6 * s1);
      shimmerY = toString (0.5 * s3);
      furAX = toString (2.2 * s1);
      furAY = toString (1.4 * s2);
      furBX = toString (1.6 * s3);
      furBY = toString (-1.2 * s1);
      fluffSeed = toString (lib.mod (frame * 5 + 7) 64);

      tailMarkL = ''
        <path d="${tailL}" fill="url(#gTailL)" stroke="#e23a86" stroke-width="1.1" stroke-opacity="0.5"/>
        <g clip-path="url(#cTailL)">
          <path d="M63 54 C53 70 43 90 32 106" fill="none" stroke="#ffe1ee" stroke-width="2.6" stroke-linecap="round" opacity="0.75" filter="url(#b10)"/>
          <path d="M70 54 C62 72 55 91 48 110" fill="none" stroke="#ee4b96" stroke-width="4.5" opacity="0.3" filter="url(#b24)"/>
          <path d="M66 56 C58 74 51 92 43 109" fill="none" stroke="#ffb1d4" stroke-width="3" opacity="0.45" filter="url(#b16)"/>
          <ellipse cx="43" cy="106" rx="7" ry="6" fill="#e23a86" opacity="0.32" filter="url(#b16)"/>
          <ellipse cx="64" cy="56" rx="3" ry="5" fill="#fff0f7" opacity="0.5" filter="url(#b06)"/>
        </g>
        <g clip-path="url(#cTailL)">
          <g filter="url(#furB)" opacity="0.24">
            <rect x="18" y="38" width="62" height="88" fill="#ffdcee"/>
          </g>
        </g>
      '';

      tailMarkR = ''
        <path d="${tailR}" fill="url(#gTailR)" stroke="#e23a86" stroke-width="1.1" stroke-opacity="0.5"/>
        <g clip-path="url(#cTailR)">
          <path d="M97 54 C107 70 117 90 128 106" fill="none" stroke="#ffe1ee" stroke-width="2.6" stroke-linecap="round" opacity="0.75" filter="url(#b10)"/>
          <path d="M90 54 C98 72 105 91 112 110" fill="none" stroke="#ee4b96" stroke-width="4.5" opacity="0.3" filter="url(#b24)"/>
          <path d="M94 56 C102 74 109 92 117 109" fill="none" stroke="#ffb1d4" stroke-width="3" opacity="0.45" filter="url(#b16)"/>
          <ellipse cx="117" cy="106" rx="7" ry="6" fill="#e23a86" opacity="0.32" filter="url(#b16)"/>
          <ellipse cx="96" cy="56" rx="3" ry="5" fill="#fff0f7" opacity="0.5" filter="url(#b06)"/>
        </g>
        <g clip-path="url(#cTailR)">
          <g filter="url(#furB)" opacity="0.24">
            <rect x="80" y="38" width="62" height="88" fill="#ffdcee"/>
          </g>
        </g>
      '';

      loopMarkL = ''
        <path d="${loopL}" fill="url(#gLoopL)" stroke="#e23a86" stroke-width="1.1" stroke-opacity="0.5"/>
        <g clip-path="url(#cLoopL)">
          <ellipse cx="28" cy="24" rx="20" ry="11" fill="#ffd1e6" opacity="0.32" filter="url(#b16)"/>
          <ellipse cx="30" cy="30" rx="20" ry="14" fill="#ffd1e6" opacity="0.28" filter="url(#b24)"/>
          <g transform="translate(${shimmerX} ${shimmerY})">
            <path d="M51 27.5 C43.5 23 36 20.5 28 21.5" fill="none" stroke="#f0479c" stroke-width="3" stroke-linecap="round" opacity="0.35" filter="url(#b10)"/>
            <path d="M52 24 C44 19 36 16.5 27 17.5 C21 18.5 17 22 15.5 27" fill="none" stroke="#fff0f7" stroke-width="3.8" stroke-linecap="round" opacity="1" filter="url(#b06)"/>
            <path d="M48 34 C40 28 31 26 23 29" fill="none" stroke="#ffd1e6" stroke-width="2.2" stroke-linecap="round" opacity="0.55" filter="url(#b10)"/>
          </g>
          <path d="M56 28 C48 35 45 44 47 53" fill="none" stroke="#ee4b96" stroke-width="4" opacity="0.5" filter="url(#b16)"/>
          <ellipse cx="62" cy="41" rx="9" ry="15" fill="#e23a86" opacity="0.3" filter="url(#b24)"/>
          <path d="M16 44 C22 52 32 56 42 56.5 C52 57 61 52 68 46.5" fill="none" stroke="#ff4f9a" stroke-width="5" opacity="0.5" filter="url(#b24)"/>
          <ellipse cx="16" cy="42" rx="6" ry="9" fill="#ee4b96" opacity="0.3" filter="url(#b16)"/>
        </g>
        <g clip-path="url(#cLoopL)">
          <g filter="url(#furA)" opacity="0.32">
            <rect x="10" y="12" width="64" height="48" fill="#ffdcee"/>
          </g>
        </g>
      '';

      loopMarkR = ''
        <path d="${loopR}" fill="url(#gLoopR)" stroke="#e23a86" stroke-width="1.1" stroke-opacity="0.5"/>
        <g clip-path="url(#cLoopR)">
          <ellipse cx="132" cy="24" rx="20" ry="11" fill="#ffd1e6" opacity="0.32" filter="url(#b16)"/>
          <ellipse cx="130" cy="30" rx="20" ry="14" fill="#ffd1e6" opacity="0.28" filter="url(#b24)"/>
          <g transform="translate(${shimmerXR} ${shimmerY})">
            <path d="M109 27.5 C116.5 23 124 20.5 132 21.5" fill="none" stroke="#f0479c" stroke-width="3" stroke-linecap="round" opacity="0.35" filter="url(#b10)"/>
            <path d="M108 24 C116 19 124 16.5 133 17.5 C139 18.5 143 22 144.5 27" fill="none" stroke="#fff0f7" stroke-width="3.8" stroke-linecap="round" opacity="1" filter="url(#b06)"/>
            <path d="M112 34 C120 28 129 26 137 29" fill="none" stroke="#ffd1e6" stroke-width="2.2" stroke-linecap="round" opacity="0.55" filter="url(#b10)"/>
          </g>
          <path d="M104 28 C112 35 115 44 113 53" fill="none" stroke="#ee4b96" stroke-width="4" opacity="0.5" filter="url(#b16)"/>
          <ellipse cx="98" cy="41" rx="9" ry="15" fill="#e23a86" opacity="0.3" filter="url(#b24)"/>
          <path d="M144 44 C138 52 128 56 118 56.5 C108 57 99 52 92 46.5" fill="none" stroke="#ff4f9a" stroke-width="5" opacity="0.5" filter="url(#b24)"/>
          <ellipse cx="144" cy="42" rx="6" ry="9" fill="#ee4b96" opacity="0.3" filter="url(#b16)"/>
        </g>
        <g clip-path="url(#cLoopR)">
          <g filter="url(#furA)" opacity="0.32">
            <rect x="86" y="12" width="64" height="48" fill="#ffdcee"/>
          </g>
        </g>
      '';

      knotMark = ''
        <g transform="translate(80 46) scale(${breathKnot}) translate(-80 -46)">
          <ellipse cx="80" cy="57" rx="13" ry="3.5" fill="#c22271" opacity="0.45" filter="url(#b10)"/>
          <rect x="65" y="34.5" width="30" height="22" rx="10" fill="url(#gKnot)" stroke="#e23a86" stroke-width="1.1" stroke-opacity="0.55"/>
          <g clip-path="url(#cKnot)">
            <rect x="65" y="43" width="30" height="5" fill="#ff5aa2" opacity="0.45" filter="url(#b06)"/>
            <ellipse cx="88" cy="39" rx="7" ry="3.4" fill="#fff0f7" opacity="0.8" filter="url(#b06)"/>
            <path d="M67 52 C74 48.5 86 48.5 93 52" fill="none" stroke="#e23a86" stroke-width="1.6" opacity="0.45" filter="url(#b06)"/>
            <ellipse cx="80" cy="54.5" rx="10" ry="2.6" fill="#d12a7b" opacity="0.3" filter="url(#b10)"/>
          </g>
        </g>
      '';

      # The bow, drawn tails first, then loops, then the knot on top.
      bow = ''
        <g transform="rotate(${tailAngL} 80 46)">
          ${tailMarkL}
        </g>
        <g transform="rotate(${tailAngR} 80 46)">
          ${tailMarkR}
        </g>
        <g transform="rotate(${tiltL} 80 46)">
          <g transform="translate(80 46) scale(${breathL}) translate(-80 -46)">
            ${loopMarkL}
          </g>
        </g>
        <g transform="rotate(${tiltR} 80 46)">
          <g transform="translate(80 46) scale(${breathR}) translate(-80 -46)">
            ${loopMarkR}
          </g>
        </g>
        ${knotMark}
      '';
    in ''<svg xmlns="http://www.w3.org/2000/svg" width="320" height="272" viewBox="0 0 160 136">
  <defs>
    <linearGradient id="gLoopL" gradientUnits="userSpaceOnUse" x1="18" y1="16" x2="62" y2="52">${satinStops}</linearGradient>
    <linearGradient id="gLoopR" gradientUnits="userSpaceOnUse" x1="142" y1="16" x2="98" y2="52">${satinStops}</linearGradient>
    <linearGradient id="gTailL" gradientUnits="userSpaceOnUse" x1="66" y1="50" x2="36" y2="118">${tailStops}</linearGradient>
    <linearGradient id="gTailR" gradientUnits="userSpaceOnUse" x1="94" y1="50" x2="124" y2="118">${tailStops}</linearGradient>
    <linearGradient id="gKnot" gradientUnits="userSpaceOnUse" x1="80" y1="34" x2="80" y2="58">
      <stop offset="0" stop-color="#ffc9e0"/>
      <stop offset="0.5" stop-color="#ff7ab8"/>
      <stop offset="1" stop-color="#ee4390"/>
    </linearGradient>
    <filter id="b06" x="-60%" y="-60%" width="220%" height="220%"><feGaussianBlur stdDeviation="0.6"/></filter>
    <filter id="b10" x="-60%" y="-60%" width="220%" height="220%"><feGaussianBlur stdDeviation="1"/></filter>
    <filter id="b16" x="-60%" y="-60%" width="220%" height="220%"><feGaussianBlur stdDeviation="1.6"/></filter>
    <filter id="b24" x="-60%" y="-60%" width="220%" height="220%"><feGaussianBlur stdDeviation="2.4"/></filter>
    <filter id="fGlow" x="-40%" y="-40%" width="180%" height="180%"><feGaussianBlur stdDeviation="3.6"/></filter>
    <filter id="fDrop" x="-30%" y="-30%" width="160%" height="160%">
      <feDropShadow dx="0" dy="1.8" stdDeviation="2.2" flood-color="#b3246a" flood-opacity="0.45"/>
    </filter>
    <filter id="fFluff" x="-25%" y="-25%" width="150%" height="150%">
      <feTurbulence type="fractalNoise" baseFrequency="0.05" numOctaves="2" seed="7" result="warp"/>
      <feDisplacementMap in="SourceGraphic" in2="warp" scale="4.5" result="warped"/>
      <feTurbulence type="fractalNoise" baseFrequency="0.42 0.6" numOctaves="3" seed="${fluffSeed}" result="fur"/>
      <feDisplacementMap in="warped" in2="fur" scale="3.4" xChannelSelector="R" yChannelSelector="G" result="disp"/>
      <feGaussianBlur in="disp" stdDeviation="1.4" result="soft"/>
      <feComponentTransfer in="soft" result="softA">
        <feFuncA type="linear" slope="0.5"/>
      </feComponentTransfer>
      <feMerge>
        <feMergeNode in="softA"/>
        <feMergeNode in="disp"/>
      </feMerge>
    </filter>
    <filter id="furA" x="-40%" y="-40%" width="180%" height="180%">
      <feTurbulence type="fractalNoise" baseFrequency="0.4" numOctaves="2" seed="11" result="n"/>
      <feOffset in="n" dx="${furAX}" dy="${furAY}" result="no"/>
      <feColorMatrix in="no" type="matrix" values="0 0 0 0 1 0 0 0 0 1 0 0 0 0 1 0 0 0 0.9 -0.12" result="w"/>
      <feGaussianBlur in="w" stdDeviation="0.8" result="wb"/>
      <feComposite in="wb" in2="SourceGraphic" operator="in"/>
    </filter>
    <filter id="furB" x="-40%" y="-40%" width="180%" height="180%">
      <feTurbulence type="fractalNoise" baseFrequency="0.3" numOctaves="2" seed="23" result="n"/>
      <feOffset in="n" dx="${furBX}" dy="${furBY}" result="no"/>
      <feColorMatrix in="no" type="matrix" values="0 0 0 0 1 0 0 0 0 1 0 0 0 0 1 0 0 0 0.9 -0.12" result="w"/>
      <feGaussianBlur in="w" stdDeviation="0.8" result="wb"/>
      <feComposite in="wb" in2="SourceGraphic" operator="in"/>
    </filter>
    <clipPath id="cLoopL"><path d="${loopL}"/></clipPath>
    <clipPath id="cLoopR"><path d="${loopR}"/></clipPath>
    <clipPath id="cTailL"><path d="${tailL}"/></clipPath>
    <clipPath id="cTailR"><path d="${tailR}"/></clipPath>
    <clipPath id="cKnot"><rect x="65" y="34.5" width="30" height="22" rx="10"/></clipPath>
  </defs>
  <g filter="url(#fFluff)">
    <g filter="url(#fGlow)" opacity="${glowOp}">
      ${bow}
    </g>
    <g filter="url(#fDrop)">
      ${bow}
    </g>
  </g>
</svg>''
