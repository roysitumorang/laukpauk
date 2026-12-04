<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/prices">Daftar Harga</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Harga</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Harga</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="GET" action="/admin/prices/index" id="search">
		<div class="mb-3">
			<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Nama Produk">
			<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> CARI</button>
			<strong>{{ page.totalItems }} Produk</strong>
		</div>
	</form>
	{% if products %}
	<form method="POST" action="/admin/prices/update{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
	{% endif %}
		<div class="table-responsive">
			<table class="table table-striped align-middle">
				<thead>
					<tr>
						<th width="25" class="text-center">No</th>
						<th class="text-center">Produk</th>
						<th class="text-center">Merchant</th>
						<th class="text-center">Harga</th>
					</tr>
				</thead>
				<tbody>
				{% for product in products %}
					<tr>
						<td class="text-end">{{ product.rank }}</td>
						<td>{{ product.name }} @ {{ product.stockUnit }}</td>
						<td>{{ product.company }}</td>
						<td class="text-center"><input class="form-control" type="text" name="prices[{{ product.id }}]" value="{{ product.price }}"></td>
					</tr>
				{% elsefor %}
					<tr>
						<td colspan="5"><i>Belum ada produk</i></td>
					</tr>
				{% endfor %}
				</tbody>
			</table>
		</div>
	{% if products %}
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</form>
	{% endif %}
	{% if page.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == page.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/prices/index{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	let search = document.getElementById('search'), url = search.action, replacement = {' ': '+', ':': '', '\/': ''};
	search.addEventListener('submit', event => {
		event.preventDefault();
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false);
</script>
