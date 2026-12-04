<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users/{{ user.id }}/products/update{% if page.current > 1%}/page:{{ page.current }}{% endif %}">Update Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/users">Daftar Member</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/{{ user.id }}">{{ user.name }}</a></li>
			<li class="breadcrumb-item active" aria-current="page">Update Produk</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Produk {{ user.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'products']) }}
		<div class="tab-content">
			<div id="user_products" class="tab-pane active">
				{{ flashSession.output() }}
				<form method="GET" action="/admin/users/{{ user.id }}/products/update" id="search">
					<div class="mb-3">
						<div class="input-group"><input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Cari"><button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> Cari</button></div>
					</div>
				</form>
				{% if userProducts %}
				<form method="POST" action="/admin/users/{{ user.id }}/products/update{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
				{% endif %}
					<div class="table-responsive">
						<table class="table table-striped align-middle">
							<thead>
								<tr>
									<th class="text-center" width="5%">No</th>
									<th class="text-center">Kategori</th>
									<th class="text-center">Produk</th>
									<th class="text-center">Harga</th>
									<th class="text-center">Stok</th>
								</tr>
							</thead>
							<tbody>
							{% for userProduct in userProducts %}
								<tr>
									<td class="text-end">
										{{ userProduct.rank }}
										<input type="hidden" name="id[]" value="{{ userProduct.id }}">
									</td>
									<td>{{ userProduct.category }}</td>
									<td>{{ userProduct.name }} ({{ userProduct.stockUnit }})</td>
									<td class="text-center"><input class="form-control" type="text" name="price[]" value="{{ userProduct.price }}"></td>
									<td class="text-center"><input class="form-control" type="text" name="stock[]" value="{{ userProduct.stock }}"></td>
								</tr>
							{% elsefor %}
								<tr>
									<td colspan="5"><i>Belum ada produk</i></td>
								</tr>
							{% endfor %}
							{% if userProducts %}
								<tr>
									<td colspan="5" class="text-end">
										<button type="submit" class="btn btn-primary">SIMPAN</button>
									</td>
								</tr>
							{% endif %}
							</tbody>
						</table>
					</div>
				{% if userProducts %}
				</form>
				{% endif %}
				{% if page.last > 1 %}
				<nav aria-label="Halaman">
					<ul class="pagination pagination-sm flex-wrap mb-0">
						{% for i in pages %}
						{% if i == page.current %}
						<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
						{% else %}
						<li class="page-item"><a class="page-link" href="/admin/users/{{ user.id }}/products/update{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
						{% endif %}
						{% endfor %}
					</ul>
				</nav>
				{% endif %}
			</div>
		</div>
	</div>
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
	}, false)
</script>
