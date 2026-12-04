<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users/{{ user.id }}/sale_packages{% if page.current > 1%}/index/page:{{ page.current }}{% endif %}">Daftar Paket Belanja</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/users">Daftar Member</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/{{ user.id }}">{{ user.name }}</a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Paket Belanja</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Paket Belanja {{ user.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'sale_packages']) }}
		<div class="tab-content">
			<div id="sale_packages" class="tab-pane active">
				{{ flashSession.output() }}
				<form method="GET" action="/admin/users/{{ user.id }}/sale_packages/index" id="search">
					<div class="mb-3">
						<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Cari">
						<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
						<a type="button" href="/admin/users/{{ user.id }}/sale_packages/create" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah</a>
					</div>
				</form>
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<thead>
							<tr>
								<th class="text-center" width="5%">No</th>
								<th class="text-center">Nama</th>
								<th class="text-center">Harga</th>
								<th class="text-center">Stok</th>
								<th class="text-center"><b>#</b></th>
							</tr>
						</thead>
						<tbody>
						{% for salePackage in salePackages %}
							<tr>
								<td class="text-end">{{ salePackage.rank }}</td>
								<td>{{ salePackage.name }}</td>
								<td>Rp. {{ salePackage.price | number_format(0, ',', '.') }}</td>
								<td>{{ salePackage.stock | orElse('-') }}</td>
								<td class="text-center">
									<a href="javascript:void(0)" data-user-id="{{ salePackage.userId }}" data-id="{{ salePackage.id }}" class="publish">
										<i class="fa-solid fa-eye{% if !salePackage.published %}-slash{% endif %} fa-2x"></i>
									</a>
									<a href="/admin/users/{{ salePackage.userId }}/sale_packages/{{ salePackage.id }}/update">
										<i class="fa-solid fa-pencil fa-2x"></i>
									</a>
								</td>
							</tr>
						{% elsefor %}
							<tr>
								<td colspan="5"><i>Belum ada data</i></td>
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
						<li class="page-item"><a class="page-link" href="/admin/users/{{ user.id }}/sale_packages{% if i > 1 %}/index{% if keyword %}/keyword:{{ keyword }}{% endif %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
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
	document.querySelectorAll('.publish').forEach(item => {
		item.addEventListener('click', event => {
			let form = document.createElement('form');
			event.preventDefault(),
			form.method = 'POST',
			form.action = '/admin/users/' + item.dataset.userId + '/sale_packages/' + item.dataset.id + '/toggle_status?next={{ next }}',
			document.body.appendChild(form),
			form.submit()
		}, false)
	}),
	search.addEventListener('submit', event => {
		if (event.preventDefault(), search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			})
		}
		location.href = url
	}, false)
</script>
