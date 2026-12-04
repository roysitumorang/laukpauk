<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/bank_accounts{% if pagination.current > 1%}/index/page:{{ pagination.current }}{% endif %}">Daftar Rekening Bank</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Rekening Bank</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Rekening Bank</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<p style="margin-left:5px"><i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/admin/bank_accounts/create" class="new">Tambah Rekening Bank</a></p>
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th class="text-center" width="5%"><b>No</b></th>
					<th class="text-center"><b>Bank</b></th>
					<th class="text-center"><b>Nomor Rekening</b></th>
					<th class="text-center"><b>Atas Nama</b></th>
					<th class="text-center"><b>#</b></th>
				</tr>
			</thead>
			<tbody>
			{% for bankAccount in bankAccounts %}
				<tr id="{{ bankAccount.id }}">
					<td class="text-end">{{ bankAccount.rank }}</td>
					<td>{{ bankAccount.bank }}</td>
					<td>{{ bankAccount.number }}</td>
					<td>{{ bankAccount.holder }}</td>
					<td class="text-center">
						<a href="javascript:void(0)" class="published" data-id="{{ bankAccount.id }}">
							{% if bankAccount.published %}
								<i class="fa-solid fa-eye fa-2x"></i>
							{% else %}
								<span class="text-danger"><i class="fa-solid fa-eye-slash fa-2x"></i></span>
							{% endif %}
						</a>
						<a href="/admin/bank_accounts/{{ bankAccount.id }}/update" title="Update"><i class="fa-solid fa-pencil fa-2x"></i></a>
					</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="5"><i>Belum ada nomor rekening</i></td>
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
			<li class="page-item"><a class="page-link" href="/admin/bank_accounts{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	document.querySelectorAll('.published').forEach(item => {
		item.addEventListener('click', event => {
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = '/admin/bank_accounts/' + item.dataset.id + '/toggle_status' + '?next=' + window.location.href.split('#')[0] + '#' + item.dataset.id,
			document.body.appendChild(form),
			form.submit()
		}, false)
	})
</script>
