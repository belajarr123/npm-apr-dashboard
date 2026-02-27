// Theme initialization script
// Place this at the TOP of index.html or as early as possible

(function() {
  // Get saved theme from localStorage
  const savedTheme = localStorage.getItem('theme') || 'dark';
  
  // Apply theme immediately to prevent flash
  document.documentElement.setAttribute('data-theme', savedTheme);
  
  // Add class to enable transitions after initial load
  window.addEventListener('load', function() {
    setTimeout(function() {
      document.documentElement.classList.add('theme-loaded');
    }, 100);
  });
})();
