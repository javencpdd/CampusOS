<script setup lang="ts">
import { useId } from "vue";
const prefix = useId();
</script>
<template>
  <svg preserveAspectRatio="xMaxYMax meet" viewBox="0 0 500 312" aria-hidden="true" focusable="false">
    <defs>
      <g :id="prefix + 'pine'">
        <path d="M0 0L-21 52H-12L-31 96H30L13 52H22Z" fill="currentColor" />
        <path d="M0 49V115M0 90L-10 82M0 74L6 68" fill="none" stroke="var(--art-dark)" stroke-width="3"/>
      </g>
      <g :id="prefix + 'arch'">
        <path d="M0 58V18A18 18 0 0 1 36 18V58Z" fill="var(--art-dark)"/>
        <path d="M7 58V25Q7 8 23 8Q27 8 30 12A15 15 0 0 0 3 21V58Z" fill="var(--art-dark)"/>
        <path d="M10 58V22A10 10 0 0 1 30 22V58" fill="var(--art-light)"/>
        <path d="M19 14V58M10 28H30" stroke="var(--art-dark)" stroke-width="3"/>
      </g>
      <g :id="prefix + 'bird'" fill="none" stroke="var(--art-dark)" stroke-width="2.2" stroke-linecap="round">
        <path d="M0 0Q7 0 11 6Q15 -2 24 -2"/>
      </g>
    </defs>
    <circle fill="var(--art-sun)" cx="370" cy="68" r="57"/>
    <path fill="#fffbed" d="M-10 74h84q6-17 36-13 27-33 61 0 22-2 28 13h26v6H-10Zm302 12h60q7-10 21-10 28-24 47 0 30-1 37 10h53v5H292Z"/>
    <use :href="'#' + prefix + 'bird'" x="36" y="53"/><use :href="'#' + prefix + 'bird'" x="78" y="35"/>
    <path d="M0 114Q84 83 152 145Q221 81 295 139Q416 56 500 141V300H0Z" fill="var(--art-light)"/>
    <path d="M0 123Q65 124 148 168Q262 90 354 168Q439 107 500 122V253H0Z" fill="var(--art-mid)"/>
    <use :href="'#' + prefix + 'pine'" x="56" y="85" color="var(--art-mid)"/><use :href="'#' + prefix + 'pine'" x="115" y="105" color="var(--tone)"/>
    <use :href="'#' + prefix + 'pine'" x="426" y="63" color="var(--art-mid)"/><use :href="'#' + prefix + 'pine'" x="465" y="96" color="var(--tone)"/>
    <path fill="#cfab75" d="M84 159H437V257H84Z"/>
    <path fill="var(--art-wall)" d="M94 157H430V252H94Z"/>
    <path fill="var(--art-mid)" d="M76 160L106 128H415L444 160Z"/>
    <path fill="var(--art-dark)" d="M76 160H444V166H76Z"/>
    <use :href="'#' + prefix + 'arch'" x="106" y="178"/><use :href="'#' + prefix + 'arch'" x="153" y="178"/>
    <use :href="'#' + prefix + 'arch'" x="330" y="178"/><use :href="'#' + prefix + 'arch'" x="377" y="178"/>
    <path fill="#dcab73" d="M205 125H317V253H205Z"/>
    <path fill="var(--art-wall)" d="M214 125H310V250H214Z"/>
    <path fill="var(--art-wall)" d="M218 56H304V148H218Z"/>
    <path fill="var(--tone)" d="M201 66L261 23L321 66Z"/>
    <path fill="var(--art-dark)" d="M201 66H321V72H201ZM261 31V3H264V31Z"/>
    <path fill="#d78652" d="M264 3L290 10L264 18Z"/>
    <circle cx="261" cy="103" r="24" fill="#fffdf1" stroke="var(--tone)" stroke-width="5"/>
    <path d="M261 87V103L275 109" stroke="var(--art-dark)" fill="none" stroke-width="4" stroke-linecap="round"/>
    <path d="M199 138H324V147H199Z" fill="var(--tone)"/>
    <path d="M230 249V189A31 31 0 0 1 292 189V249Z" fill="var(--art-dark)"/>
    <path d="M241 249V195A25 25 0 0 1 291 195V249Z" fill="var(--art-mid)"/>
    <path d="M263 170V249M244 192H290" stroke="var(--art-dark)" stroke-width="4"/>
    <path fill="var(--art-light)" d="M0 238Q62 206 186 245H345Q420 203 500 235V312H0Z"/>
    <path fill="#fff0bf" d="M227 245H296Q291 260 337 270T418 312H183Q232 279 288 280Q190 268 227 245"/>
    <path fill="var(--art-mid)" d="M0 195Q82 226 128 270Q182 240 216 273L126 312H0ZM500 192Q467 223 445 225Q410 210 347 258Q434 267 500 251Z"/>
    <use :href="'#' + prefix + 'pine'" transform="translate(63 134) scale(1.35)" color="#2d6555"/>
    <use :href="'#' + prefix + 'pine'" transform="translate(461 122) scale(1.2)" color="#2c6253"/>
    <path fill="var(--art-dark)" d="M0 217Q126 315 182 280L228 312H0ZM500 235Q421 241 390 283Q453 259 500 273Z"/>
  </svg>
</template>
