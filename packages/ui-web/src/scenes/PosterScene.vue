<template>
  <svg preserveAspectRatio="xMaxYMax meet" viewBox="0 0 500 312" aria-hidden="true" focusable="false">
    <g transform="translate(230 168)">
      <circle r="137" fill="var(--art-light)"/>
      <path v-for="n in 14" :key="n" :transform="'rotate('+n*360/14+')'" fill="var(--art-sun)" d="M-4-11-19-110Q0-148 19-110L4-11Z"/>
      <circle r="67" fill="var(--tone)"/>
      <path stroke="var(--art-wall)" stroke-width="6" fill="none" stroke-linecap="round" d="M-32 11q33 44 65-3m-50-23v-9m32 9v-9"/>
    </g>
    <path fill="var(--art-dark)" d="M313 53 491 14l-58 103-48-20-24 26-3-33z"/>
    <path fill="var(--art-mid)" d="m358 90 133-76-106 83-24 26z"/>
    <path fill="none" stroke="var(--tone)" stroke-width="3" stroke-dasharray="6 7" d="M327 91q-43-97-173-55T80 151Q20 156 10 270"/>
    <path fill="var(--art-mid)" d="M500 181Q389 280 318 263T158 312h342Z"/>
    <path fill="var(--art-dark)" d="M500 236Q406 293 310 312h190Z"/>
    <path fill="var(--art-sun)" d="m423 133 6 29 31 4-28 11-2 31-12-29-30-5 29-9Z"/>
  </svg>
</template>
