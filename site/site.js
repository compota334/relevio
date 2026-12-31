document.querySelectorAll('.copy').forEach(function (b) {
  var label = b.textContent;
  b.addEventListener('click', function () {
    var text = b.parentNode.querySelector('pre').textContent;
    navigator.clipboard.writeText(text).then(function () { b.textContent = b.dataset.copied; },
      function () { b.textContent = b.dataset.failed; });
    setTimeout(function () { b.textContent = label; }, 2000);
  });
});
