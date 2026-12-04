<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users">Daftar Member</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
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
				<font size="2">
					<strong>Pending:</strong>&nbsp;{{ totalPendingUsers }} /
					<strong>Aktif:</strong>&nbsp;{{ totalActiveUsers }} /
					<strong>Suspended:</strong>&nbsp;{{ totalSuspendedUsers }}
				</font>
			</div>
			{{ tag.form(['action': '/admin/users', 'method': 'GET', 'id': 'search']) }}
				<table class="table table-striped">
					<tr>
						<td><i class="fa-solid fa-tag"></i> Status</td>
						<td>
							{{ tag.selectField('status', userStatus, currentStatus, []) }}
						</td>
						<td class="text-nowrap"><i class="fa-solid fa-users"></i> Role</td>
						<td>
							{{ tag.selectField('role_id', roles, currentRole, [], ['id', 'name'], '- semua -') }}
						</td>
					</tr>
					<tr>
						<td class="text-nowrap" colspan="4">
							<i class="fa-solid fa-user"></i> Nama / Toko / Nomor HP
							{{ tag.inputText('keyword', keyword, ['size': 20, 'placeholder': 'Nama / Toko / Nomor HP']) }}
							<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
							<a type="button" href="/admin/users/excel" target="_blank" class="btn btn-success"><i class="fa-regular fa-file-excel"></i> Excel</a>
						</td>
					</tr>
				</table>
			{{ tag.close('form') }}
			<table class="table table-striped">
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
							<font size="4"><a href="/admin/users/{{ user.id }}" title="{{ user.name }}">{{ user.name }}{% if user.company %} / {{ user.company }}{% endif %}</a></font>
							<br>
							<i class="fa-solid fa-users"></i>&nbsp;&nbsp;{{ user.role }}<br>
							{% if user.email %}
							<i class="fa-solid fa-envelope"></i>&nbsp;&nbsp;<a href="mailto:{{ user.email }}" target="_blank">{{ user.email }}</a><br>
							{% endif %}
							<i class="fa-solid fa-key"></i>&nbsp;&nbsp;{{ user.apiKey | orElse('-') }}<br>
							<i class="fa-solid fa-mobile-screen-button"></i>&nbsp;&nbsp;{{ user.mobilePhone }}<br>
							<i class="fa-solid fa-right-to-bracket"></i>&nbsp;
							{% if user.lastLogin %}
							<a href="/admin/users/{{ user.id }}/login_history">{{ user.lastLogin }}</a>
							{% else %}
							No login yet
							{% endif %}
							{% if user.village %}
							<br><i class="fa-solid fa-house"></i>&nbsp;&nbsp;{{ user.village }}, {{ user.subdistrict }}, {{ user.city }}, {{ user.province }}
							{% endif %}
							{% if user.latitude and user.longitude %}
							<br><i class="fa-solid fa-location-dot"></i>&nbsp;&nbsp;{{ user.latitude }}, {{ user.longitude }}
							{% endif %}
						</td>
						<td>
							<i class="fa-regular fa-calendar-check"></i> {{ user.createdAt | datetime }}<br>
							<br><i class="fa-solid fa-money-bill"></i>&nbsp;{% if user.deposit %}Rp. {{ user.deposit | number_format }}{% else %}-{% endif %}
						</td>
						<td>
							{% if user.status == 'HOLD' %}
							<a href="javascript:void(0)" onclick="confirm('Anda yakin mengaktifkan member ini ?')&amp;&amp;(location.href='/admin/users/{{ user.id }}/activate')" title="Hold"><font color="#FF0000"><i class="fa-regular fa-user fa-2x"></i></font></a>
							{% elseif user.status == 'ACTIVE' %}
							<a href="javascript:void(0)" onclick="confirm('Anda yakin menonaktifkan member ini ?')&amp;&amp;(location.href='/admin/users/{{ user.id }}/suspend')" title="Active"><i class="fa-solid fa-user fa-2x"></i></a>
							{% else %}
							<a href="javascript:void(0)" onclick="confirm('Anda yakin mengaktifkan kembali member ini ?')&amp;&amp;(location.href='/admin/users/{{ user.id }}/reactivate')" title="Suspended"><font color="#FF0000"><i class="fa-solid fa-user-xmark fa-2x"></i></font></a>
							{% endif %}
						</td>
						<td>
							{% if user.status == 'ACTIVE' %}
								<a href="/admin/users/{{ user.id }}" title="Detail"><i class="fa-solid fa-arrow-up-right-from-square fa-2x"></i></a>
								{% if user.role == 'Buyer' %}
									<a href="/admin/orders/create/buyer_id:{{ user.id }}"><i class="fa-solid fa-cart-plus fa-2x"></i></a>
								{% endif %}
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
			{% if pagination.last > 1 %}
			<div class="weepaging">
				<p>
					<b>Halaman:</b>&nbsp;&nbsp;
					{% for i in pages %}
						{% if i == pagination.current %}
							<b>{{ i }}</b>
						{% else %}
							<a href="/admin/users/index{% if currentStatus %}/status:{{ currentStatus }}{% endif %}{% if currentRole %}/role_id:{{ currentRole }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a>
						{% endif %}
					{% endfor %}
				</p>
			</div>
		</div>
	</div>
	{% endif %}
	</div>
</div>
<script>
	document.querySelector('#search').addEventListener('submit', event => {
		let url = '/admin/users/index', replacement = {' ': '+', ':': '', '\/': ''};
		event.preventDefault(),
		event.target.status.value && (url += '/status:' + event.target.status.value),
		event.target.role_id.value && (url += '/role_id:' + event.target.role_id.value),
		event.target.keyword.value && (url += '/keyword:' + event.target.keyword.value.trim().replace(/ |:|\//g, match => {
			return replacement[match];
		})),
		location.href = url
	}, false)
</script>
