<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/product_groups">Group Produk</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Group Produk</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Group Produk</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_product_group', ['expand': 'group']) }}
		<div class="tab-content">
			<div id="group" class="tab-pane active">
				{{ flashSession.output() }}
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<tr>
							<td>
								<form method="GET" action="/admin/product_groups/index" id="search">
									<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Nama">&nbsp;
									<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
									<a type="button" href="/admin/product_groups/create" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah</a>
								</form>
							</td>
						</tr>
					</table>
				</div>
				<div class="table-responsive">
					<table class="table table-striped align-middle">
						<thead>
							<tr>
								<th width="1%">No</th>
								<th>Nama</th>
								<th>Link</th>
								<th>Jumlah Produk</th>
								<th>#</th>
							</tr>
						</thead>
						<tbody>
						{% for productGroup in productGroups %}
							<tr id="{{ productGroup.id }}">
								<td>{{ productGroup.rank }}</td>
								<td>{{ productGroup.name }}</td>
								<td>{{ productGroup.url | orElse('-') }}</td>
								<td>{{ productGroup.totalProducts }}</td>
								<td>
									<a href="/admin/product_group_members/index/product_group_id:{{ productGroup.id }}"><i class="fa-solid fa-circle-info fa-2x"></i></a>
									<a href="javascript:void(0)" class="published" data-id="{{ productGroup.id }}" data-published="{{ productGroup.published }}">
										<i class="fa-solid fa-eye{% if !productGroup.published %}-slash{% endif %} fa-2x"></i>
									</a>
									<a href="/admin/product_groups/update/{{ productGroup.id }}?next={{ next }}" title="Ubah"><i class="fa-solid fa-pen-to-square fa-2x"></i></a>
									{% if !productGroup.totalProducts %}
										<a href="javascript:void(0)" class="delete" data-id="{{ productGroup.id }}" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a>
									{% endif %}
								</td>
							</tr>
						{% elsefor %}
							<tr>
								<td colspan="5"><i>Belum ada group produk</i></td>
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
						<li class="page-item"><a class="page-link" href="/admin/product_groups/index{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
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
	let url = search.action;
	document.querySelectorAll('.published').forEach(item => {
		item.addEventListener('click', event => {
			let form = document.createElement('form');
			event.preventDefault(),
			form.method = 'POST',
			form.action = '/admin/product_groups/' + item.dataset.id + '/toggle_status?next={{ next }}',
			document.body.appendChild(form),
			form.submit()
		}, false)
	}),
	document.querySelectorAll('.delete').forEach(item => {
		item.addEventListener('click', event => {
			let form = document.createElement('form');
			event.preventDefault(),
			form.method = 'POST',
			form.action = '/admin/product_groups/delete/' + item.dataset.id + '?next={{ next }}',
			document.body.appendChild(form),
			form.submit()
		}, false)
	}),
	document.querySelector('#search')?.addEventListener('submit', event => {
		event.preventDefault();
		if (event.target.keyword.value) {
			url += '/keyword:' + event.target.keyword.value.trim().replace(/ |:|\//g, match => {
				return {' ': '+', ':': '', '\/': ''}[match];
			})
		}
		location.href = url
	}, false)
</script>
