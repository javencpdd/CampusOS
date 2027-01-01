<template>
  <svg preserveAspectRatio="xMaxYMax meet" viewBox="0 0 500 312" aria-hidden="true" focusable="false">
    <path fill="var(--art-light)" d="M24 236A201 201 0 0 1 425 236Z"/>
    <circle cx="386" cy="90" r="56" fill="var(--art-sun)" />
    <path fill="var(--art-wall)" d="M54 92h28q4-8 15-5 11-23 32-10 9-2 15 10h29v5ZM292 61h28q3-9 13-8 12-17 29-4 10-3 16 7h26v5Z"/>
    <path fill="var(--art-mid)" d="M0 169q45 29 90 0t100 8L395 145q58-38 105-39v185H0Z"/>
    <path fill="var(--art-dark)" d="M42 174h410v83H42z"/>
    <g fill="var(--art-wall)">
      <path d="M44 184h397v8H44zM90 197h9v50h-9zM390 197h9v50h-9z"/>
      <path v-for="x in [53,70,112,129,352,369,410,427]" :key="x" :transform="'translate('+x+' 0)'" d="M0 206a5 5 0 0 1 10 0v38H0Z"/>
    </g>
    <path fill="var(--tone)" d="M133 136 241 76l110 60v11H133Z"/>
    <path fill="var(--art-wall)" d="m153 132 88-45 90 45ZM136 145h211v10H136zM135 247h214v10H135z"/>
    <path fill="var(--art-mid)" d="M146 155h191v92H146z"/>
    <g v-for="x in [149,182,215,251,284,317]" :key="x" :transform="'translate('+x+' 0)'">
      <path fill="var(--art-wall)" d="M0 159h18v6h-3v72h3v6H0v-6h3v-72H0z"/>
      <path fill="var(--art-dark)" d="M-3 155h24v4H-3z"/>
    </g>
    <path fill="var(--art-dark)" d="M231 208a11 11 0 0 1 22 0v39h-22z"/>
    <path fill="var(--art-light)" d="M0 260q111-16 200 0t300-7v59H0Z"/>
    <path fill="var(--art-wall)" d="M181 255h121l80 57H102Z"/>
    <path stroke="var(--art-mid)" stroke-width="3" d="M176 260h133M163 270h158M148 281h192"/>
    <g v-for="(x,i) in [18,65,121,380,437,486]" :key="x" :transform="'translate('+x+' '+(i%2*19)+')'">
      <path fill="var(--tone)" d="M-31 206q10-74 30-99 22 19 32 99a31 27 0 1 1-62 0"/>
      <path d="M0 272V164m0 48-14-16m14 4 12-12" stroke="var(--art-mid)" stroke-width="4" fill="none"/>
    </g>
    <path fill="var(--art-dark)" d="M0 254q61-7 83 20t82 38H0ZM330 312q60-46 92-43t78-17v60Z"/>
  </svg>
</template>
