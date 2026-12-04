<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/users">Daftar Member</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/">
					<i class="fa-solid fa-house"></i>
				</a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Member</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Member</h2>
</div>
<div class="card-body">
		{{ partial('partials/tabs_user', ['expand': 'users']) }}
	<div class="tab-content">
		<div id="users" class="tab-pane active">
			{{ flashSession.output() }}
			<div style="padding:10px;background:#e5f2ff;font-size:14px;color:#333333">
				<strong>Total Members:</strong>&nbsp;{{ totalUsers }} members /
				<small>
					<strong>Pending:</strong>&nbsp;{{ totalPendingUsers }} /
					<strong>Aktif:</strong>&nbsp;{{ totalActiveUsers }} /
					<strong>Suspended:</strong>&nbsp;{{ totalSuspendedUsers }}
				</small>
			</div>
			<div class="table-responsive">
				<table class="table table-striped align-middle">
					<tr>
						<td>
							<!-- Main Content //-->
							<form action="/users" method="GET" id="search">
								<b>Cari berdasarkan:</b>
								<select class="form-select" name="status">
									{% for value, label in status %}
									<option value="{{ value }}"{% if currentStatus == value %} selected{% endif %}>{{ label }}</option>
									{% endfor %}
								</select>&nbsp;&nbsp;
								<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Nama / Nomor HP">&nbsp;
								<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
							</form>
						</td>
					</tr>
				</table>
			</div>
			<div class="table-responsive">
				<table class="table table-striped align-middle">
					<thead>
						<tr>
							<th width="5%"><b>No</b></th>
							<th><b>Name</b></th>
							<th colspan="2"><b>Status</b></th>
							<th><b>#</b></th>
						</tr>
					</thead>
					<tbody>
						{% for user in users %}
						<tr id="{{ user.id }}">
							<td>{{ user.rank }}</td>
							<td>
								<span class="fs-5"><a href="/users/{{ user.id }}" title="{{ user.name }}">{{ user.name }}</a></span>
								<br>
								<i class="fa-solid fa-square-phone"></i>&nbsp;&nbsp;{{ user.mobilePhone }}<br>
								<i class="fa-solid fa-right-to-bracket"></i>&nbsp;
								{% if user.lastLogin %}
								<a href="/users/{{ user.id }}/login_history">{{ user.lastLogin }}</a>
								{% else %}
								No login yet
								{% endif %}
								{% if user.village %}
								<br><i class="fa-solid fa-house"></i>&nbsp;&nbsp;{{ user.village }}, {{ user.subdistrict }}, {{ user.city }}, {{ user.province }}
								{% endif %}
							</td>
							<td>
								Join Date {{ date('d M Y', strtotime(user.createdAt)) }}<br>
							</td>
							<td>
								{% if user.status == 'HOLD' %}
								<a href="javascript:confirm('Anda yakin mengaktifkan member ini ?')&amp;&amp;(location.href='/users/{{ user.id }}/activate')" title="Activated"><img src="/assets/image/bullet-red.png"></a>
								<b><span class="text-danger">HOLD</span></b>&nbsp;
								{% if user.email %}<a href="mailto:{{ user.email }}" title="Kirim email"><img src="/assets/image/send-email-small.png" alt="Kirim email"></a>{% endif %}
								{% elseif user.status == 'ACTIVE' %}
								<a href="javascript:confirm('Anda yakin menonaktifkan member ini ?')&amp;&amp;(location.href='/users/{{ user.id }}/suspend')" title="Hold"><img src="/assets/image/bullet-green.png"></a>&nbsp;<b>ACTIVE</b>
								{% else %}
								<a href="javascript:confirm('Anda yakin mengaktifkan kembali member ini ?')&amp;&amp;(location.href='/users/{{ user.id }}/reactivate')" title="Reactivated"><img src="/assets/image/bullet-red.png"></a>
								<b><span class="text-danger">SUSPENDED</span></b>
								{% endif %}
							</td>
							<td>
								{% if user.status == 'ACTIVE' %}
								<a href="/users/{{ user.id }}/update" title="Ubah"><i class="fa-solid fa-pen-to-square fa-2x"></i></a><br>
								{% endif %}
							</td>
						</tr>
						{% elsefor %}
						<tr>
							<td colspan="5">Belum ada member</td>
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
					<li class="page-item"><a class="page-link" href="/users/index{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
					{% endif %}
					{% endfor %}
				</ul>
			</nav>
		</div>
	</div>
	{% endif %}
	</div>
</div>
<script>
	let search = document.getElementById('search'), url = '/users/index', replacement = {' ': '+', ':': '', '\/': ''};
	search.addEventListener('submit', event => {
		event.preventDefault();
		if (search.status.value) {
			url += '/status:' + search.status.value;
		}
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false)
</script>
