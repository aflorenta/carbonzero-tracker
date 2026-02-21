<script setup lang="ts">
import ActivityForm from '../components/ActivityForm.vue'
import ActivityList from '../components/ActivityList.vue'
</script>

<template>
  <div class="dashboard-header">
    <h1>Bienvenue ! 👋</h1>
    <p>Suivez votre empreinte carbone et ayez un impact positif dès aujourd'hui.</p>
  </div>
  
  <div class="dashboard">
    <section class="left-panel">
      <ActivityForm />
    </section>
    
    <section class="right-panel">
      <ActivityList />
    </section>
  </div>
</template>

<style scoped>
.dashboard-header {
  margin-bottom: 2.5rem;
  text-align: center;
}

.dashboard-header h1 {
  font-size: 2.5rem;
  font-weight: 700;
  color: var(--text-primary);
  margin-bottom: 0.5rem;
}

.dashboard-header p {
  color: var(--text-secondary);
  font-size: 1.1rem;
}

.dashboard {
  display: grid;
  grid-template-columns: 1fr;
  gap: 2rem;
  max-width: 1000px;
  margin: 0 auto;
}

@media (min-width: 860px) {
  .dashboard-header {
    text-align: left;
    max-width: 1000px;
    margin: 0 auto 2.5rem;
  }
  .dashboard {
    grid-template-columns: 350px 1fr;
    align-items: flex-start;
  }
}
</style>
