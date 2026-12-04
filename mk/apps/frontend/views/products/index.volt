<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/products">Daftar Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Produk</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Produk</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form action="/products" method="GET" id="search">
		<table class="table table-striped">
			<tr>
				<td>
					Kategori :
					<select name="category_id">
						<option value="">Semua</option>
						{% for category in categories %}
						<option value="{{ category.id}}"{% if category.id == categoryId %} selected{% endif %}>{{ category.name }} ({{ category.total_products }})</option>
						{% endfor %}
					</select>
					Status :
					<select name="published">
						<option value="">Semua</option>
						<option value="1"{% if published %} selected{% endif %}>Tampil</option>
						<option value="0"{% if published === 0 %} selected{% endif %}>Tersembunyi</option>
					</select>
					Nama :
					<input type="text" name="keyword" value="{{ keyword }}" placeholder="ID / Nama">&nbsp;
					<input type="submit" value="CARI" class="btn btn-info">
				</td>
			</tr>
		</table>
	</form>
	<i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/products/create" title="Tambah Produk">Tambah Produk</a>
	{% if page.totalItems %}
	<span style="float:right"><strong>{{ page.totalItems }} Product{% if page.totalItems > 1 %}s{% endif %}</strong></span>
	{% endif %}
	<table class="table table-striped">
		<thead>
			<tr>
				<th width="25" class="text-center"><b>No</b></th>
				<th colspan="2" class="text-center"><b>Produk</b></th>
				<th class="text-center"><b>#</b></th>
			</tr>
		</thead>
		<tbody>
		{% for product in products %}
			{% if product.published %}
				{% set background = '' %}
			{% else %}
				{% set background = ' style="opacity:0.4;filter:alpha(opacity=40)"' %}
			{% endif %}
			<tr id="{{ product.id }}">
				<td{{ background }} class="text-end">{{ product.rank }}</td>
				<td{{ background }} width="5%">
					<img src="{{ product.thumbnail(120) }}" border="0">
				</td>
				<td{{ background }}>
					<font size="4">{{ product.name }}</font><br>
					<strong>ID :</strong>&nbsp;#{{ product.id }}<br>
					<strong>Satuan :</strong>&nbsp;{{ product.stockUnit }}<br>
					<strong>Kategori :</strong>&nbsp;{{ product.category.name }}
				</td>
				<td{{ background }} class="text-center">
					<a href="/products/{{ product.id}}/update?next={{ next }}" title="Ubah"><i class="fa-solid fa-pen-to-square fa-2x"></i></a>
					<a href="javascript:void(0)" class="published" data-id="{{ product.id }}" data-published="{{ product.published }}">
						{% if product.published %}
						<i class="fa-solid fa-eye fa-2x"></i>
						{% else %}
						<font color="#FF0000"><i class="fa-solid fa-eye-slash fa-2x"></i></font>
						{% endif %}
					</a>
					<a href="javascript:void(0)" data-id="{{ product.id }}" class="delete" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="4"><i>Belum ada produk</i></td>
			</tr>
		{% endfor %}
		</tbody>
	</table>
	{% if page.last > 1 %}
	<div class="weepaging">
		<p>
			<b>Halaman:</b>&nbsp;&nbsp;
			{% for i in pages %}
				{% if i == page.current %}
				<b>{{ i }}</b>
				{% else %}
				<a href="/products/index{% if categoryId %}/category_id:{{ categoryId }}{% endif %}{% if is_int(published) %}/published:{{ published }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>
<script>
	let items = document.querySelectorAll('.published,.delete'), i = items.length, search = document.getElementById('search'), url = '/products/index', replacement = {' ': '+', ':': '', '\/': ''};
	search.addEventListener('submit', event => {
		event.preventDefault();
		if (search.category_id.value) {
			url += '/category_id:' + search.category_id.value;
		}
		if (search.published.value) {
			url += '/published:' + search.published.value;
		}
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false);
	for ( ; i--; ) {
		let item = items[i];
		item.onclick = () => {
			if ('delete' === item.className && !confirm('Anda yakin ingin menghapus product ini ?')) {
				return !1
			}
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = 'delete' === item.className
			? '/products/' + item.dataset.id + '/delete'
			: '/products/' + item.dataset.id + '/' + (item.dataset.published == 1 ? 'unpublish' : 'publish') + '?next=' + window.location.href.split('#')[0] + '#' + item.dataset.id,
			document.body.appendChild(form),
			form.submit()
		}
	}
</script>
