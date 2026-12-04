<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/product_categories">Daftar Kategori Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Kategori Produk</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Kategori Produk</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<tr>
				<td>
					<form method="GET" action="/admin/product_categories" id="search">
						<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Nama">&nbsp;
						<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> CARI</button>
						<a type="button" href="/admin/product_categories/create" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah</a>
					</form>
				</td>
			</tr>
		</table>
	</div>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th width="1%"><b>No</b></th>
					<th><b>Nama</b></th>
					<th><b>Permalink</b></th>
					<th><b>#</b></th>
				</tr>
			</thead>
			<tbody>
			{% for category in categories %}
				<tr id="{{ category.id }}">
					<td>{{ category.rank }}</td>
					<td>
						{% if category.picture %}
							<a class="image-popup-no-margins" href="/assets/image/{{ category.picture }}">
								<img src="{{ category.thumbnail }}">
							</a>
							<br>
						{% endif %}
						<a href="/admin/products/index/category_id:{{ category.id }}" title="{{ category.name }}" target="_blank">{{ category.name }} ({{ category.totalProducts }})</a>
					</td>
					<td>
						<i>{{ category.permalink }}</i>
					</td>
					<td>
						<a href="javascript:void(0)" class="published" data-id="{{ category.id }}" data-published="{{ category.published }}">
							<i class="fa-solid fa-eye{% if !category.published %}-slash{% endif %} fa-2x"></i>
						</a>
						<a href="/admin/product_categories/{{ category.id }}/update" title="Ubah"><i class="fa-solid fa-pen-to-square fa-2x"></i></a>
						{% if !category.totalProducts %}
						<a href="javascript:void(0)" class="delete" data-id="{{ category.id }}" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a>
						{% endif %}
					</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="3"><i>Belum ada kategori</i></td>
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
			<li class="page-item"><a class="page-link" href="/admin/product_categories/index{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	let items = document.querySelectorAll('.published,.delete'), i = items.length, search = document.getElementById('search'), url = '/admin/product_categories/', replacement = {' ': '+', ':': '', '\/': ''};
	for ( ; i--; ) {
		let item = items[i];
		items[i].onclick = () => {
			if ('delete' === item.className && !confirm('Anda yakin ingin menghapus kategori ini ?')) {
				return !1
			}
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = 'delete' === item.className
			? url + item.dataset.id + '/delete'
			: url + item.dataset.id + '/toggle_status?next=' + window.location.href.split('#')[0] + '#' + item.dataset.id,
			document.body.appendChild(form),
			form.submit()
		}
	}
	search.addEventListener('submit', event => {
		event.preventDefault();
		url += 'index';
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false)
</script>
