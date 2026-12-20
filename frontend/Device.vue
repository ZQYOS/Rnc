<script setup lang="ts">
defineProps<{ kind: string }>();
</script>
<template>
  <svg class="hardware" viewBox="0 0 120 96" aria-hidden="true">
    <defs>
      <linearGradient id="metal" x2=".8" y2="1">
        <stop stop-color="#fcfdff" />
        <stop offset=".5" stop-color="#c8cdd6" />
        <stop offset="1" stop-color="#9299a8" />
      </linearGradient>
      <linearGradient id="edge" x2="0" y2="1">
        <stop stop-color="#b6becd" />
        <stop offset="1" stop-color="#707988" />
      </linearGradient>
      <linearGradient id="sky" x2=".6" y2="1">
        <stop stop-color="#79e6ff" />
        <stop offset=".65" stop-color="#1f7bf6" />
        <stop offset="1" stop-color="#4940dd" />
      </linearGradient>
    </defs>
    <ellipse cx="60" cy="84" rx="43" ry="3" fill="#506088" opacity=".14" />
    <g v-if="kind === 'macmini' || kind === 'macstudio'">
      <rect x="34" y="73" width="52" height="11" rx="5" fill="#333942" />
      <g :transform="kind === 'macstudio' ? 'translate(0,-14)' : ''">
        <rect
          x="16"
          y="48"
          width="88"
          :height="kind === 'macstudio' ? 45 : 31"
          rx="11"
          fill="url(#edge)"
        />
        <path
          d="M17 45L29 23Q32 18 40 18H80Q88 18 91 23L103 45Q109 58 95 59H25Q11 58 17 45"
          fill="url(#metal)"
          stroke="#aeb7c4"
        />
        <path
          d="M36 67h6m6 0h6"
          stroke="#242931"
          stroke-width="3"
          stroke-linecap="round"
        />
        <circle cx="83" cy="67" r="2.4" fill="#303541" />
        <circle cx="93" cy="67" r="1.4" fill="white" />
      </g>
    </g>
    <g v-else-if="kind === 'macpro'">
      <rect x="32" y="6" width="56" height="80" rx="7" fill="url(#metal)" />
      <path
        v-for="n in 10"
        :key="n"
        :d="'M40 ' + (n * 6 + 11) + 'h39'"
        stroke="#687486"
        stroke-width="3"
        stroke-dasharray="3 3"
      />
    </g>
    <g v-else-if="kind === 'macbook' || kind === 'laptop'">
      <rect
        x="14"
        y="17"
        width="92"
        height="62"
        rx="6"
        :fill="kind === 'macbook' ? '#747988' : '#252936'"
      />
      <rect x="17" y="20" width="86" height="55" rx="4" fill="url(#sky)" />
      <path
        v-if="kind === 'macbook'"
        d="M17 70 Q49 66 66 39 T103 28V75H17"
        fill="#77eadf"
      />
      <path v-else d="M17 66L58 31 103 68V75H17Z" fill="#2444ba" />
      <path
        v-if="kind === 'macbook'"
        d="M50 19h20v4q0 2-3 2H53q-3 0-3-2"
        fill="#272834"
      />
      <path
        d="M6 77h108q-1 7-10 7H16q-9 0-10-7"
        :fill="kind === 'macbook' ? 'url(#metal)' : '#43495a'"
      />
    </g>
    <g
      v-else
      :transform="kind === 'desktop' ? 'translate(-1,8) scale(.84)' : ''"
    >
      <path d="M50 62h20l3 17h9v4H38v-4h9Z" fill="url(#metal)" />
      <rect
        x="10"
        y="10"
        width="100"
        height="61"
        rx="5"
        :fill="kind === 'desktop' ? '#292f3e' : 'url(#metal)'"
      />
      <rect
        x="14"
        y="14"
        width="92"
        :height="kind === 'desktop' ? 53 : 45"
        rx="2"
        fill="url(#sky)"
      />
      <path d="M14 53Q41 24 62 42T106 27V59H14" fill="#3b40cc" opacity=".68" />
      <g v-if="kind === 'desktop'">
        <rect x="102" y="19" width="34" height="70" rx="5" fill="#34394c" />
        <rect x="107" y="24" width="24" height="60" rx="3" fill="#222837" />
        <circle cx="119" cy="34" r="3" fill="#71dffe" />
        <path
          d="M112 64h14m-14 5h14m-14 5h14"
          stroke="#525f77"
          stroke-width="2"
        />
      </g>
    </g>
  </svg>
</template>
<style scoped>
.hardware {
  width: 108px;
  height: 88px;
  stroke: none;
}
.offline .hardware {
  filter: grayscale(0.85);
  opacity: 0.65;
}
.list .hardware {
  width: 42px;
  height: 34px;
}
.identity .hardware {
  width: 23px;
  height: 20px;
}
</style>
