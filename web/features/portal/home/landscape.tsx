/** 青禾田野。插图只衬托当前要做的事，不承担信息表达。 */
function Tree({ x, y, k = 1 }: { x: number; y: number; k?: number }) {
  return (
    <g transform={`translate(${x} ${y}) scale(${k})`}>
      <path
        d="M0 -50C-10 -49 -14 -26 -13 -17 Q-13 -7 0 -8 Q12 -8 12 -18 C12 -30 8 -50 0 -50"
        fill="#248f80"
      />
      <path
        d="M0 -50 Q-6 -23 0 -8 Q-13 -7 -13 -17C-14 -26 -10 -49 0 -50"
        fill="#4bbc88"
      />
      <path d="M-1 0 L0 -30 L1 0Z" fill="#1b615b" />
    </g>
  )
}
function Mill({ x, y, k = 1 }: { x: number; y: number; k?: number }) {
  return (
    <g transform={`translate(${x} ${y}) scale(${k})`}>
      <path d="M-4 87 L-1 0 H1 L4 87Z" fill="#eff8fc" />
      <path d="M-4 87 L-1 0 H0 L-1 87Z" fill="#8cb4ce" />
      {[17, 137, 257].map((a) => (
        <g key={a} transform={`rotate(${a})`}>
          <path d="M0 0 L-3 -12 Q-1 -45 1 -56 Q2 -48 2 -15Z" fill="#fff" />
          <path d="M0 0 L-3 -12 L1 -56 L0 -14Z" fill="#c4e2f7" />
        </g>
      ))}
      <circle cx="0" cy="0" r="4" fill="#7eb2d4" />
      <circle cx="1" cy="-1" r="3.5" fill="white" />
    </g>
  )
}
export function Landscape({ dark }: { dark: boolean }) {
  return (
    <svg
      aria-hidden="true"
      className="field"
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 840 252"
      width="840"
      height="252"
    >
      <defs>
        <linearGradient id="sky" x2="0" y2="1">
          <stop className="sky-edge" stopColor={dark ? "#17355c" : "#a9d8ff"} />
          <stop offset=".24" stopColor={dark ? "#264975" : "#c3e5ff"} />
          <stop offset=".73" stopColor={dark ? "#477498" : "#f9ffed"} />
        </linearGradient>
        <linearGradient id="haze">
          <stop stopColor={dark ? "#1d283b" : "#f1f8ff"} />
          <stop
            offset=".16"
            stopColor={dark ? "#1d283b" : "#f1f8ff"}
            stopOpacity=".86"
          />
          <stop
            offset=".58"
            stopColor={dark ? "#1d283b" : "#f1f8ff"}
            stopOpacity="0"
          />
        </linearGradient>
      </defs>
      <path fill="url(#sky)" d="M0 0H832Q840 0 840 8V252H0Z" />
      <circle cx="598" cy="110" r="60" fill={dark ? "#e7f6ff" : "#fff6ca"} />
      <g fill="white" opacity={dark ? 0.24 : 0.78}>
        <path d="M315 91 Q330 84 346 84 Q360 61 386 76 Q407 74 410 84 Q435 84 452 91Z" />
        <path d="M674 42 Q690 36 705 36 Q720 18 740 32 Q750 30 764 39 L797 42Z" />
        <path d="M491 114 L509 110 Q530 95 544 110 L579 114Z" />
        <path d="M253 47 L279 43 Q289 29 310 40 Q333 40 337 45 L361 47Z" />
      </g>
      <g opacity={dark ? 0.62 : 1}>
        <path
          fill="#b0d7f5"
          d="M0 174Q103 157 218 163Q276 134 328 130L371 137L443 110Q478 102 532 130L576 124L638 140L702 114L733 130L812 113L840 117V231H0Z"
        />
        <path
          fill="#7ebbe1"
          d="M0 196L210 155Q272 134 309 140L418 167L478 147L546 159L714 124L840 146V224H0Z"
        />
        <path
          fill="#63baba"
          d="M203 164 Q309 123 470 173 Q585 182 668 139 Q747 111 840 95 V220 H190Z"
        />
        <path
          fill="#359d9c"
          d="M528 175Q600 163 722 125Q765 111 840 117L840 200Z"
        />
        <Mill x={696} y={76} k={1.04} />
        <Mill x={798} y={88} k={0.62} />
        <path
          fill="#65c588"
          d="M250 202Q540 176 692 153Q768 141 840 132V252H250Z"
        />
        <path fill="#9dd970" d="M0 183Q224 131 506 189T840 216V252H0Z" />
        <path fill="#d8ec80" d="M96 201Q220 143 480 184L621 225H202Z" />
        <Tree x={415} y={179} k={0.52} />
        <Tree x={434} y={182} k={0.84} />
        <Tree x={449} y={184} k={0.57} />
        <Tree x={765} y={153} k={0.7} />
        <Tree x={782} y={152} k={0.53} />
        <path fill="#e5ee87" d="M840 141Q522 169 377 246H840Z" />
        <path fill="#b6de62" d="M840 151Q676 153 478 224L545 252H840Z" />
        <path
          fill="#8bd266"
          d="M840 165C654 163 560 198 482 225L515 249L840 231Z"
        />
        <path
          fill="#55c185"
          d="M840 176Q612 170 489 237L601 252H836Q840 252 840 245Z"
        />
        <path
          fill="#fcf7cd"
          d="M703 158Q510 186 585 207Q674 231 682 252H594Q590 236 536 213Q468 187 703 158Z"
        />
        <path fill="#4bbe8c" d="M0 185Q204 147 419 206Q523 232 570 252H0Z" />
        <path fill="#7bcf70" d="M0 201Q225 141 537 241Q342 187 132 237H0Z" />
        <path
          fill="#23a584"
          d="M840 193Q748 176 609 223L689 252H832Q840 252 840 244Z"
        />
        <Tree x={732} y={206} k={1.07} />
        <Tree x={758} y={207} k={1.59} />
        <Tree x={785} y={206} k={0.89} />
        <path
          fill="#168b79"
          d="M840 222Q771 189 650 241L680 252H832Q840 252 840 244Z"
        />
        <path fill="#309f7a" d="M0 234Q211 193 358 225L451 252H0Z" />
        <path
          fill="#278d77"
          d="M318 252Q330 225 351 238Q356 206 390 219Q402 215 411 229Q429 217 438 238Q456 226 473 252Z"
        />
        <path
          fill="#126e68"
          d="M739 252Q750 228 769 233Q781 211 802 225Q824 193 840 208V244Q840 252 832 252Z"
        />
        <g fill="#fff1ad">
          {[
            [455, 207],
            [466, 217],
            [461, 211],
            [327, 201],
            [331, 197],
            [335, 202],
            [702, 196],
            [711, 193],
            [720, 196],
            [712, 200],
            [806, 183],
            [818, 181],
          ].map(([x, y]) => (
            <circle key={x} cx={x} cy={y} r="2" />
          ))}
        </g>
      </g>
      <path fill="url(#haze)" d="M0 0H840V252H0Z" />
      <path
        fill="none"
        stroke={dark ? "#b4d9ff" : "#558dd2"}
        strokeWidth="1.8"
        strokeDasharray="5 6"
        strokeLinecap="round"
        d="M156 143C246 96 364 175 380 124C394 81 332 92 354 121C374 143 443 115 490 68"
      />
      <path fill="#295fce" d="M456 52L551 21L509 88L496 66L485 75L482 59Z" />
      <path fill="white" d="M456 52L551 21L482 59Z" />
      <path fill="#5f9bea" d="M482 59L551 21L495 65L485 75Z" />
      <path fill="#fafdff" d="M495 65L551 21L509 88Z" />
      <path
        fill="none"
        stroke={dark ? "#bddff2" : "#4285ad"}
        strokeWidth="2"
        strokeLinecap="round"
        d="M594 40Q600 39 604 44Q606 38 611 38 M631 54Q636 52 638 57Q641 52 645 52"
      />
    </svg>
  )
}
