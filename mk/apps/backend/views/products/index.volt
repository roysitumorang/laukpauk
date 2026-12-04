<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/products">Daftar Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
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
	{{ tag.form(['action': '/admin/products/index', 'method': 'GET', 'id': 'search']) }}
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold">Kategori</label>
				{{ tag.selectField('category_id', categories, categoryId, ['class': 'form-select'], null, '- semua kategori -') }}
			</div>
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold">Status</label>
				{{ tag.selectField('published', ['Tersembunyi', 'Tampil'], published, ['class': 'form-select'], null, '- semua -') }}
			</div>
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold">ID / Nama</label>
				{{ tag.inputText('keyword', keyword, ['class': 'form-control', 'placeholder': 'ID / Nama']) }}
			</div>
			<div class="col-sm-6 col-lg">
				<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> CARI</button>
				<a type="button" href="/admin/products/create" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah</a>
			</div>
		</div>
	{{ tag.close('form') }}
	{% if pagination.totalItems %}
	<span class="float-end"><strong>Total : {{ pagination.totalItems }} produk</strong></span>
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
						<a href="/admin/products/{{ product.id}}/update?next={{ next }}" title="Ubah"><i class="fa-solid fa-pen-to-square fa-2x"></i></a>
						<a href="javascript:void(0)" class="published" data-id="{{ product.id }}" data-published="{{ product.published }}">
							<i class="fa-solid fa-eye{% if !product.published %}-slash{% endif %} fa-2x"></i>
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
	{% if pagination.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == pagination.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/products/index{% if categoryId %}/category_id:{{ categoryId }}{% endif %}{% if ctype_digit(published) %}/published:{{ published }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	document.querySelector('#search')?.addEventListener('submit', event => {
		let url = event.target.action, replacement = {' ': '+', ':': '', '\/': ''};
		event.preventDefault(),
		event.target.category_id.value && (url += '/category_id:' + event.target.category_id.value),
		event.target.published.value && (url += '/published:' + event.target.published.value),
		event.target.keyword.value && (url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
			return replacement[match]
		})),
		location.href = url
	}, false),
	document.querySelectorAll('.published').forEach(item => {
		item.addEventListener('click', event => {
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = '/admin/products/' + event.target.parentNode.dataset.id + '/toggle_status?next=' + window.location.href.split('#')[0] + '#' + event.target.parentNode.dataset.id,
			document.body.appendChild(form),
			form.submit()
		}, false)
	}),
	document.querySelectorAll('.delete').forEach(item => {
		item.addEventListener('click', event => {
			if (!confirm('Anda yakin ingin menghapus produk ini ?')) {
				return false
			}
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = '/admin/products/' + event.target.parentNode.dataset.id + '/delete',
			document.body.appendChild(form),
			form.submit()
		}, false)
	})
</script>
