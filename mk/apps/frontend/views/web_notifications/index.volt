<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/web_notifications">Notifikasi</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/web_notifications">Notifikasi</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Notifikasi</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th width="1%"><b>No</b></th>
					<th><b>Keterangan</b></th>
					<th><b>Tanggal</b></th>
					<th><b>Status</b></th>
				</tr>
			</thead>
			<tbody>
			{% for notification in notifications %}
				<tr class="notification"{% if !notification.readAt %} data-id="{{ notification.id }}"{% endif %} data-target-url="{{ notification.merchantTargetUrl }}">
					<td>{{ notification.rank }}</td>
					<td>{{ notification.title }}<br><strong>Link:</strong>&nbsp;{{ notification.merchantTargetUrl }}</td>
					<td>{{ notification.createdAt }}</td>
					<td>{% if notification.readAt %}Read{% else %}<i><span class="text-danger">Unread</span></i>{% endif %}</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="4"><i>Belum ada data</i></td>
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
			<li class="page-item"><a class="page-link" href="/web_notifications/index/page:{{ i }}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	for (let notifications = document.querySelectorAll('.notification'), i = notifications.length; i--; ) {
		let notification = notifications[i];
		notification.setAttribute('style', 'cursor:pointer'),
		notification.onclick = () => {
			if (this.dataset.id) {
				fetch('/web_notifications/update/' + this.dataset.id + '/read:1')
			}
			location.href = this.dataset.targetUrl;
		}
	}
</script>
