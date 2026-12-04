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
		<div class="mb-3">
			Kategori :
			<select class="form-select" name="category_id">
				<option value="">Semua</option>
				{% for category in categories %}
				<option value="{{ category.id}}"{% if category.id == categoryId %} selected{% endif %}>{{ category.name }} ({{ category.total_products }})</option>
				{% endfor %}
			</select>
			Status :
			<select class="form-select" name="published">
				<option value="">Semua</option>
				<option value="1"{% if published %} selected{% endif %}>Tampil</option>
				<option value="0"{% if published === 0 %} selected{% endif %}>Tersembunyi</option>
			</select>
			Nama :
			<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="ID / Nama">&nbsp;
			<input type="submit" value="CARI" class="btn btn-primary">
		</div>
	</form>
	<i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/products/create" title="Tambah Produk">Tambah Produk</a>
	{% if page.totalItems %}
	<span class="float-end"><strong>{{ page.totalItems }} Product{% if page.totalItems > 1 %}s{% endif %}</strong></span>
	{% endif %}
	<div class="table-responsive">
		<table class="table table-striped align-middle">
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
						<img src="{{ product.thumbnail(120) }}">
					</td>
					<td{{ background }}>
						<span class="fs-5">{{ product.name }}</span><br>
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
							<span class="text-danger"><i class="fa-solid fa-eye-slash fa-2x"></i></span>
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
	</div>
	{% if page.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == page.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/products/index{% if categoryId %}/category_id:{{ categoryId }}{% endif %}{% if is_int(published) %}/published:{{ published }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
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
