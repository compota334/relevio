document.querySelectorAll('.copy').forEach(function (b) {
  b.addEventListener('click', function () {
    var text = b.parentNode.querySelector('pre').textContent;
    navigator.clipboard.writeText(text).then(function () { b.textContent = 'Copied'; },
      function () { b.textContent = 'Select and copy'; });
    setTimeout(function () { b.textContent = 'Copy'; }, 2000);
  });
});
