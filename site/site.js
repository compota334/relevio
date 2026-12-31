// The pages work without any of this.
document.querySelectorAll('.copy').forEach(function (b) {
  var label = b.textContent;
  b.hidden = false;
  b.addEventListener('click', function () {
    var pre = b.parentNode.querySelector('pre');
    function say(text) {
      b.textContent = text;
      setTimeout(function () { b.textContent = label; }, 2000);
    }
    function select() {
      getSelection().selectAllChildren(pre);
      say(b.dataset.failed);
    }
    // There is no clipboard outside https and localhost.
    if (!navigator.clipboard) return select();
    navigator.clipboard.writeText(pre.textContent).then(function () { say(b.dataset.copied); }, select);
  });
});

var menu = document.querySelector('.langs');
if (menu) {
  document.addEventListener('click', function (e) { if (!menu.contains(e.target)) menu.open = false; });
  menu.addEventListener('focusout', function (e) {
    if (e.relatedTarget && !menu.contains(e.relatedTarget)) menu.open = false;
  });
  menu.addEventListener('keydown', function (e) {
    if (e.key !== 'Escape' || !menu.open) return;
    menu.open = false;
    menu.querySelector('summary').focus();
  });
}

var video = document.querySelector('.demo video');
if (video && matchMedia('(prefers-reduced-motion: reduce)').matches) {
  video.autoplay = false;
  video.pause();
}

// 404.html has every language: keep the one of the address, else the reader's.
var lost = document.querySelector('.lost');
if (lost) {
  var all = Array.from(lost.children);
  var folder = location.pathname.slice(lost.dataset.base.length).split('/')[0].toLowerCase();
  var one = all.find(function (s) { return s.lang.toLowerCase() === folder; });
  if (!one && folder !== 'articles') {
    navigator.languages.some(function (want) {
      return one = all.find(function (s) { return s.lang.split('-')[0] === want.split('-')[0].toLowerCase(); });
    });
  }
  one = one || all[0];
  all.forEach(function (s) { s.hidden = s !== one; });
  document.documentElement.lang = one.lang;
  document.title = one.querySelector('h1').textContent + ' - relevio';
}
