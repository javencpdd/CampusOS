<template>
  <svg preserveAspectRatio="xMaxYMax meet" viewBox="0 0 500 312" aria-hidden="true" focusable="false">
    <circle cx="291" cy="139" r="123" fill="var(--art-dark)" />
    <g fill="none" stroke="var(--art-mid)" stroke-width="1.6">
      <ellipse cx="276" cy="150" rx="219" ry="68" transform="rotate(-24 276 150)"/>
      <ellipse cx="280" cy="150" rx="183" ry="91" transform="rotate(22 280 150)"/>
      <circle cx="291" cy="139" r="135" stroke-dasharray="3 11"/>
    </g>
    <path fill="var(--art-sun)" d="M280 55a59 59 0 1 0 75 73 69 69 0 0 1-75-73Z"/>
    <circle cx="422" cy="67" r="10" fill="var(--art-sun)" />
    <circle cx="148" cy="231" r="7" fill="var(--art-light)" />
    <path v-for="pair in ['170 60','316 57','378 150','228 163','83 183','460 184','197 113','340 190']"
      :key="pair" :transform="'translate('+pair+')'" d="M0-9Q1-1 8 0Q1 1 0 9Q-1 1-8 0Q-1-1 0-9" fill="var(--art-wall)" />
    <path fill="var(--art-mid)" d="M37 312q100-148 242-84Q420 156 500 162v150Z"/>
    <path fill="var(--tone)" d="M0 284q96-63 206-29Q412 220 500 188v124H0Z"/>
    <g transform="translate(280 174)">
      <path fill="var(--art-light)" d="M0 60h104v50H0zM4 55a47 47 0 0 1 94 0Z"/>
      <path fill="var(--art-dark)" d="M28 56q0-45 18-49h10q-16 13-14 49ZM-6 55h116v10H-6zM4 110V96h96v14Z"/>
      <path fill="var(--art-sun)" d="M9 74h22v12H9zM41 74h22v12H41zM73 74h22v12H73z"/>
      <path fill="var(--art-wall)" d="M34 32-21 2l8-14 56 30Z"/>
    </g>
    <path fill="var(--art-dark)" d="M0 302q184-61 272-32t228-8v50H0Z" />
  </svg>
</template>
