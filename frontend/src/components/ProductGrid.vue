<script setup>
import { ref, onMounted } from 'vue'

const products = ref([])
const pageInfo = ref({})
const loading = ref(false)
const error = ref(null)
const keyword = ref('')
const page = ref(1)

async function load() {
  loading.value = true
  error.value = null
  try {
    const params = new URLSearchParams({ page: page.value, limit: 50 })
    if (keyword.value) params.set('keyword', keyword.value)
    const res = await fetch(`/api/products?${params}`)
    if (!res.ok) throw new Error(await res.text())
    const data = await res.json()
    products.value = data.nodes ?? []
    pageInfo.value = data.pageInfo ?? {}
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  load()
}

function fmt(val) {
  return (val / 100).toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' })
}

function stars(rating) {
  const full = Math.floor(rating)
  const half = rating - full >= 0.5 ? 1 : 0
  return { full, half, empty: 5 - full - half }
}

function fmtDate(ts) {
  return new Date(ts * 1000).toLocaleDateString('pt-BR')
}

onMounted(load)
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <header class="bg-orange-500 px-4 py-3 flex items-center gap-3 sticky top-0 z-10 shadow">
      <span class="text-white font-bold text-xl">🛍️ Shopee Afiliados</span>
      <form @submit.prevent="search" class="flex flex-1 max-w-lg gap-2 ml-4">
        <input
          v-model="keyword"
          type="text"
          placeholder="Buscar produtos..."
          class="flex-1 rounded px-3 py-1.5 text-sm outline-none"
        />
        <button type="submit" class="bg-white text-orange-500 font-semibold px-4 py-1.5 rounded text-sm hover:bg-orange-50">
          Buscar
        </button>
      </form>
    </header>

    <main class="max-w-7xl mx-auto px-4 py-6">
      <!-- Error -->
      <div v-if="error" class="bg-red-100 text-red-700 rounded p-4 mb-4">{{ error }}</div>

      <!-- Loading -->
      <div v-if="loading" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3">
        <div v-for="n in 10" :key="n" class="bg-white rounded-lg h-72 animate-pulse" />
      </div>

      <!-- Grid -->
      <div v-else class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-3">
        <a
          v-for="p in products"
          :key="p.itemId"
          :href="p.productLink"
          target="_blank"
          rel="noopener"
          class="bg-white rounded-lg overflow-hidden shadow-sm hover:shadow-md transition-shadow flex flex-col"
        >
          <div class="relative">
            <img :src="p.imageUrl" :alt="p.productName" class="w-full aspect-square object-cover" loading="lazy" />
            <span v-if="p.priceDiscountRate" class="absolute top-1 left-1 bg-orange-500 text-white text-xs font-bold px-1.5 py-0.5 rounded">
              -{{ p.priceDiscountRate }}%
            </span>
            <span class="absolute top-1 right-1 bg-green-600 text-white text-xs font-bold px-1.5 py-0.5 rounded">
              {{ p.commissionRate }}% com.
            </span>
          </div>

          <div class="p-2 flex flex-col gap-1 flex-1">
            <p class="text-xs text-gray-700 line-clamp-2 leading-snug">{{ p.productName }}</p>

            <!-- Stars -->
            <div class="flex items-center gap-0.5 text-orange-400 text-xs">
              <span v-for="_ in stars(p.ratingStar).full" :key="'f'+_">★</span>
              <span v-for="_ in stars(p.ratingStar).half" :key="'h'+_" class="opacity-60">★</span>
              <span v-for="_ in stars(p.ratingStar).empty" :key="'e'+_" class="text-gray-300">★</span>
              <span class="text-gray-400 ml-1">{{ p.ratingStar?.toFixed(1) }}</span>
            </div>

            <!-- Price -->
            <div class="mt-auto">
              <div v-if="p.priceDiscountRate" class="text-gray-400 text-xs line-through">{{ fmt(p.priceMax) }}</div>
              <div class="text-orange-500 font-bold text-sm">{{ fmt(p.priceMin || p.price) }}</div>
            </div>

            <!-- Offer period -->
            <div class="text-gray-400 text-xs border-t pt-1 mt-1">
              {{ fmtDate(p.periodStartTime) }} – {{ fmtDate(p.periodEndTime) }}
            </div>
          </div>
        </a>
      </div>

      <!-- Pagination -->
      <div v-if="!loading && products.length" class="flex justify-center items-center gap-4 mt-8">
        <button
          @click="page--; load()"
          :disabled="page <= 1"
          class="px-4 py-2 rounded bg-white shadow text-sm disabled:opacity-40"
        >← Anterior</button>
        <span class="text-sm text-gray-600">Página {{ page }}</span>
        <button
          @click="page++; load()"
          :disabled="!pageInfo.hasNextPage"
          class="px-4 py-2 rounded bg-white shadow text-sm disabled:opacity-40"
        >Próxima →</button>
      </div>
    </main>
  </div>
</template>
